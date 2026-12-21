import json
import sqlite3
import tempfile
import unittest
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from threading import Barrier

import journal_store as store


class JournalTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.path = Path(directory.name) / "journal.sqlite"
        self.first = {"id": "a", "note": "Приседания"}
        self.second = {"id": "b", "note": "Жим"}
        store.initialize(self.path)

    def change(self, before, after):
        return store.write(self.path, "/local/entry", {"owner": "", "before": before, "after": after})

    def test_two_tabs_create_different_workouts(self):
        barrier = Barrier(2)

        def create(entry):
            barrier.wait(timeout=5)
            return self.change(None, entry)

        with ThreadPoolExecutor(max_workers=2) as pool:
            list(pool.map(create, [self.first, self.second]))
        self.assertCountEqual(store.read(self.path)["entries"], [self.first, self.second])
        self.change(self.first, None)
        self.assertEqual(store.read(self.path)["entries"], [self.second])

    def test_stale_edit_and_deletion_cannot_overwrite_newer_work(self):
        self.change(None, self.first)
        edited = {**self.first, "note": "Новая программа"}
        self.change(self.first, edited)
        for stale_change in [None, {**self.first, "note": "Другая программа"}]:
            with self.assertRaises(store.Conflict):
                self.change(self.first, stale_change)
        self.assertEqual(self.change(self.first, edited)["entries"], [edited])
        self.change(edited, None)
        with self.assertRaises(store.Conflict):
            self.change(edited, self.first)

    def test_restore_and_backup_do_not_discard_concurrent_edits(self):
        original = self.change(None, self.first)
        latest = self.change(None, self.second)
        backup = {"owner": "example", "revision": 1, "entries": [self.first]}
        with self.assertRaises(store.Conflict):
            store.write(self.path, "/local", {**backup, "localVersion": original["localVersion"]})
        saved = store.write(self.path, "/local/backup", {"previousOwner": "", "previousRevision": 0,
                                                        "owner": "example", "revision": 1})
        self.assertEqual(saved["entries"], latest["entries"])
        restored = store.write(self.path, "/local", {**backup, "localVersion": saved["localVersion"]})
        self.assertEqual(restored["entries"], [self.first])
        self.assertEqual((restored["owner"], restored["revision"]), ("example", 1))

    def test_existing_diary_survives_upgrade_and_restart(self):
        legacy = self.path.with_name("legacy.sqlite")
        previous = {"entries": [self.first, self.second], "owner": "example", "revision": 9}
        with store.transaction(legacy, write=True) as db:
            db.execute("CREATE TABLE journal(id INTEGER PRIMARY KEY, body TEXT NOT NULL)")
            db.execute("INSERT INTO journal VALUES(1, ?)", (json.dumps(previous),))
        store.initialize(legacy)
        store.initialize(legacy)
        self.assertEqual(store.read(legacy), {**previous, "localVersion": 0})

    def test_failed_restore_leaves_original_diary_intact(self):
        original = self.change(None, self.first)
        invalid = {**original, "entries": [self.second, self.second]}
        with self.assertRaises(sqlite3.IntegrityError):
            store.write(self.path, "/local", invalid)
        self.assertEqual(store.read(self.path), original)


if __name__ == "__main__":
    unittest.main()
