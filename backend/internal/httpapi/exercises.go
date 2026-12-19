package httpapi

import (
	"database/sql"
	"net/http"
	"strings"
	"time"
)

type exerciseDTO struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	MuscleGroup string    `json:"muscleGroup"`
	CreatedAt   time.Time `json:"createdAt"`
}

type exerciseCreate struct {
	Name        string `json:"name"`
	MuscleGroup string `json:"muscleGroup"`
}

type exerciseUpdate struct {
	Name        *string `json:"name"`
	MuscleGroup *string `json:"muscleGroup"`
}

func (s *Server) listExercises(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT id::text, name, muscle_group, created_at
		FROM exercises WHERE user_id = $1 AND is_archived = false
		ORDER BY name`, userID(r))
	if err != nil {
		internalError(w, "list exercises", err)
		return
	}
	defer rows.Close()
	items := make([]exerciseDTO, 0)
	for rows.Next() {
		var item exerciseDTO
		if err := rows.Scan(&item.ID, &item.Name, &item.MuscleGroup, &item.CreatedAt); err != nil {
			internalError(w, "read exercises", err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		internalError(w, "iterate exercises", err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) createExercise(w http.ResponseWriter, r *http.Request) {
	var input exerciseCreate
	if err := decodeJSON(w, r, &input); err != nil {
		badRequest(w, err)
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.MuscleGroup = strings.TrimSpace(input.MuscleGroup)
	if input.Name == "" || len(input.Name) > 100 || len(input.MuscleGroup) > 80 {
		writeError(w, http.StatusBadRequest, "name is required (max 100 characters); muscleGroup max is 80")
		return
	}
	var item exerciseDTO
	err := s.db.QueryRowContext(r.Context(), `
		INSERT INTO exercises (user_id, name, muscle_group)
		VALUES ($1, $2, $3)
		RETURNING id::text, name, muscle_group, created_at`, userID(r), input.Name, input.MuscleGroup).
		Scan(&item.ID, &item.Name, &item.MuscleGroup, &item.CreatedAt)
	if err != nil {
		internalError(w, "create exercise", err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) getExercise(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID(id) {
		writeError(w, http.StatusBadRequest, "invalid exercise id")
		return
	}
	item, err := s.exerciseByID(r, userID(r), id)
	if err != nil {
		notFoundOrInternal(w, "get exercise", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) updateExercise(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID(id) {
		writeError(w, http.StatusBadRequest, "invalid exercise id")
		return
	}
	var input exerciseUpdate
	if err := decodeJSON(w, r, &input); err != nil {
		badRequest(w, err)
		return
	}
	if input.Name == nil && input.MuscleGroup == nil {
		writeError(w, http.StatusBadRequest, "at least one field is required")
		return
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" || len(name) > 100 {
			writeError(w, http.StatusBadRequest, "name must contain 1 to 100 characters")
			return
		}
		input.Name = &name
	}
	if input.MuscleGroup != nil {
		group := strings.TrimSpace(*input.MuscleGroup)
		if len(group) > 80 {
			writeError(w, http.StatusBadRequest, "muscleGroup max is 80 characters")
			return
		}
		input.MuscleGroup = &group
	}
	var item exerciseDTO
	err := s.db.QueryRowContext(r.Context(), `
		UPDATE exercises SET name = COALESCE($3, name), muscle_group = COALESCE($4, muscle_group), updated_at = now()
		WHERE id = $1 AND user_id = $2 AND is_archived = false
		RETURNING id::text, name, muscle_group, created_at`, id, userID(r), input.Name, input.MuscleGroup).
		Scan(&item.ID, &item.Name, &item.MuscleGroup, &item.CreatedAt)
	if err != nil {
		notFoundOrInternal(w, "update exercise", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) deleteExercise(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID(id) {
		writeError(w, http.StatusBadRequest, "invalid exercise id")
		return
	}
	result, err := s.db.ExecContext(r.Context(), `
		UPDATE exercises SET is_archived = true, updated_at = now()
		WHERE id = $1 AND user_id = $2 AND is_archived = false`, id, userID(r))
	if err != nil {
		internalError(w, "archive exercise", err)
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		internalError(w, "archive exercise", err)
		return
	}
	if count == 0 {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) exerciseByID(r *http.Request, ownerID, id string) (exerciseDTO, error) {
	var item exerciseDTO
	err := s.db.QueryRowContext(r.Context(), `
		SELECT id::text, name, muscle_group, created_at FROM exercises
		WHERE id = $1 AND user_id = $2 AND is_archived = false`, id, ownerID).
		Scan(&item.ID, &item.Name, &item.MuscleGroup, &item.CreatedAt)
	if err == sql.ErrNoRows {
		return item, sql.ErrNoRows
	}
	return item, err
}
