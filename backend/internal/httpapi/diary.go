package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
)

type snapshot struct {
	Revision int64           `json:"revision"`
	Entries  json.RawMessage `json:"entries"`
}

func (s *Server) diary(w http.ResponseWriter, r *http.Request) {
	var snap snapshot
	if r.Method == http.MethodGet {
		err := s.db.QueryRowContext(r.Context(), "SELECT revision, entries FROM diary_snapshots WHERE user_id=$1", userID(r)).Scan(&snap.Revision, &snap.Entries)
		if errors.Is(err, sql.ErrNoRows) {
			snap.Entries = json.RawMessage("[]")
		} else if err != nil {
			internalError(w, "read diary", err)
			return
		}
	} else {
		if err := decodeJSON(w, r, &snap); err != nil || len(snap.Entries) == 0 || snap.Entries[0] != '[' || snap.Revision < 0 {
			writeError(w, 400, "invalid snapshot")
			return
		}
		var revision int64
		var err error
		if snap.Revision == 0 {
			err = s.db.QueryRowContext(r.Context(), "INSERT INTO diary_snapshots(user_id,revision,entries) VALUES($1,1,$2) ON CONFLICT DO NOTHING RETURNING revision", userID(r), string(snap.Entries)).Scan(&revision)
		} else {
			err = s.db.QueryRowContext(r.Context(), "UPDATE diary_snapshots SET revision=revision+1, entries=$2 WHERE user_id=$1 AND revision=$3 RETURNING revision", userID(r), string(snap.Entries), snap.Revision).Scan(&revision)
		}
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 409, "revision conflict")
			return
		}
		if err != nil {
			internalError(w, "write diary", err)
			return
		}
		snap.Revision = revision
	}
	writeJSON(w, 200, snap)
}
