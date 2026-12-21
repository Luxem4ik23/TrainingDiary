"""SQLite storage for the desktop diary."""
import json
import sqlite3
from contextlib import contextmanager, closing


class Conflict(Exception):
    """The operation was based on a different version of the diary."""


@contextmanager
def transaction(path, *, write=False):
    with closing(sqlite3.connect(path)) as db, db:
        db.execute("BEGIN IMMEDIATE" if write else "BEGIN")
        yield db


def workout_id(entry):
    if not isinstance(entry, dict) or not isinstance(entry.get("id"), str) or not entry["id"]:
        raise ValueError("Missing workout ID")
    return entry["id"]


def insert_entries(db, entries):
    if not isinstance(entries, list):
        raise ValueError("Expected a list of workouts")
    db.executemany("INSERT INTO workouts(id, body) VALUES(?, ?)",
                   ((workout_id(entry), json.dumps(entry)) for entry in entries))


def initialize(path):
    with transaction(path, write=True) as db:
        db.execute("CREATE TABLE IF NOT EXISTS journal(id INTEGER PRIMARY KEY CHECK(id=1), body TEXT NOT NULL)")
        db.execute("CREATE TABLE IF NOT EXISTS workouts(id TEXT PRIMARY KEY NOT NULL, body TEXT NOT NULL)")
        row = db.execute("SELECT body FROM journal WHERE id=1").fetchone()
        state = json.loads(row[0]) if row else {"entries": []}
        if "entries" in state:
            # Migrate the previous single-row diary and its account binding together.
            insert_entries(db, state["entries"])
            metadata = {"owner": state.get("owner", ""), "revision": state.get("revision", 0), "localVersion": 0}
            db.execute("INSERT OR REPLACE INTO journal(id, body) VALUES(1, ?)", (json.dumps(metadata),))


def load_state(db):
    return json.loads(db.execute("SELECT body FROM journal WHERE id=1").fetchone()[0])


def snapshot(db, state):
    rows = db.execute("SELECT body FROM workouts ORDER BY rowid")
    return {**state, "entries": [json.loads(body) for (body,) in rows]}


def read(path):
    with transaction(path) as db:
        return snapshot(db, load_state(db))


def change_entry(db, state, data):
    before, after = data["before"], data["after"]
    entry_id = workout_id(before if after is None else after)
    if before is not None and workout_id(before) != entry_id:
        raise ValueError("Cannot change a workout ID")
    if data["owner"] != state["owner"]:
        raise Conflict()
    row = db.execute("SELECT body FROM workouts WHERE id=?", (entry_id,)).fetchone()
    current = json.loads(row[0]) if row else None
    if current == after:
        return False
    if current != before:
        raise Conflict()
    if after is None:
        db.execute("DELETE FROM workouts WHERE id=?", (entry_id,))
    elif before is None:
        db.execute("INSERT INTO workouts(id, body) VALUES(?, ?)", (entry_id, json.dumps(after)))
    else:
        db.execute("UPDATE workouts SET body=? WHERE id=?", (json.dumps(after), entry_id))
    return True


def write(path, route, data):
    with transaction(path, write=True) as db:
        state = load_state(db)
        changed = True
        if route == "/local/entry":
            changed = change_entry(db, state, data)
        else:
            if route == "/local":
                # Only an explicit restore may replace every workout.
                if data.get("localVersion") != state["localVersion"]:
                    raise Conflict()
                db.execute("DELETE FROM workouts")
                insert_entries(db, data["entries"])
            elif route == "/local/backup":
                if (data["previousOwner"], data["previousRevision"]) != (state["owner"], state["revision"]):
                    raise Conflict()
            else:
                raise ValueError("Unknown operation")
            state["owner"], state["revision"] = data["owner"], data["revision"]
        if changed:
            state["localVersion"] += 1
            db.execute("UPDATE journal SET body=? WHERE id=1", (json.dumps(state),))
        return snapshot(db, state)
