package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
)

type setInput struct {
	Repetitions int     `json:"repetitions"`
	WeightKG    float64 `json:"weightKg"`
}

type workoutExerciseInput struct {
	ExerciseID string     `json:"exerciseId"`
	Position   int        `json:"position"`
	Sets       []setInput `json:"sets"`
}

type workoutInput struct {
	StartedAt       string                 `json:"startedAt"`
	DurationMinutes int                    `json:"durationMinutes"`
	Notes           string                 `json:"notes"`
	Exercises       []workoutExerciseInput `json:"exercises"`
}

type setDTO struct {
	ID          string  `json:"id"`
	SetNumber   int     `json:"setNumber"`
	Repetitions int     `json:"repetitions"`
	WeightKG    float64 `json:"weightKg"`
}

type workoutExerciseDTO struct {
	ID         string   `json:"id"`
	ExerciseID string   `json:"exerciseId"`
	Name       string   `json:"name"`
	Position   int      `json:"position"`
	Sets       []setDTO `json:"sets"`
}

type workoutDTO struct {
	ID              string               `json:"id"`
	StartedAt       time.Time            `json:"startedAt"`
	DurationMinutes int                  `json:"durationMinutes"`
	Notes           string               `json:"notes"`
	CreatedAt       time.Time            `json:"createdAt"`
	UpdatedAt       time.Time            `json:"updatedAt"`
	Exercises       []workoutExerciseDTO `json:"exercises,omitempty"`
}

func (s *Server) listWorkouts(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT id::text, started_at, duration_minutes, notes, created_at, updated_at
		FROM workouts WHERE user_id = $1 ORDER BY started_at DESC`, userID(r))
	if err != nil {
		internalError(w, "list workouts", err)
		return
	}
	defer rows.Close()
	items := make([]workoutDTO, 0)
	for rows.Next() {
		var item workoutDTO
		if err := rows.Scan(&item.ID, &item.StartedAt, &item.DurationMinutes, &item.Notes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			internalError(w, "read workouts", err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		internalError(w, "iterate workouts", err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) createWorkout(w http.ResponseWriter, r *http.Request) {
	var input workoutInput
	if err := decodeJSON(w, r, &input); err != nil {
		badRequest(w, err)
		return
	}
	started, err := validateWorkout(input)
	if err != nil {
		badRequest(w, err)
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w, "start workout transaction", err)
		return
	}
	defer tx.Rollback()
	var id string
	var createdAt, updatedAt time.Time
	err = tx.QueryRowContext(r.Context(), `
		INSERT INTO workouts (user_id, started_at, duration_minutes, notes)
		VALUES ($1, $2, $3, $4)
		RETURNING id::text, created_at, updated_at`, userID(r), started, input.DurationMinutes, strings.TrimSpace(input.Notes)).
		Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		internalError(w, "create workout", err)
		return
	}
	if err := insertWorkoutExercises(r, tx, userID(r), id, input.Exercises); err != nil {
		badRequest(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		internalError(w, "commit workout", err)
		return
	}
	item := workoutDTO{ID: id, StartedAt: started, DurationMinutes: input.DurationMinutes, Notes: strings.TrimSpace(input.Notes), CreatedAt: createdAt, UpdatedAt: updatedAt}
	item, err = s.workoutByID(r, userID(r), id)
	if err != nil {
		internalError(w, "read created workout", err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) getWorkout(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID(id) {
		writeError(w, http.StatusBadRequest, "invalid workout id")
		return
	}
	item, err := s.workoutByID(r, userID(r), id)
	if err != nil {
		notFoundOrInternal(w, "get workout", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) updateWorkout(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID(id) {
		writeError(w, http.StatusBadRequest, "invalid workout id")
		return
	}
	var input workoutInput
	if err := decodeJSON(w, r, &input); err != nil {
		badRequest(w, err)
		return
	}
	started, err := validateWorkout(input)
	if err != nil {
		badRequest(w, err)
		return
	}
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w, "start workout transaction", err)
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(r.Context(), `
		UPDATE workouts SET started_at = $3, duration_minutes = $4, notes = $5, updated_at = now()
		WHERE id = $1 AND user_id = $2`, id, userID(r), started, input.DurationMinutes, strings.TrimSpace(input.Notes))
	if err != nil {
		internalError(w, "update workout", err)
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		internalError(w, "update workout", err)
		return
	}
	if count == 0 {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `DELETE FROM workout_exercises WHERE workout_id = $1`, id); err != nil {
		internalError(w, "replace workout exercises", err)
		return
	}
	if err := insertWorkoutExercises(r, tx, userID(r), id, input.Exercises); err != nil {
		badRequest(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		internalError(w, "commit workout update", err)
		return
	}
	item, err := s.workoutByID(r, userID(r), id)
	if err != nil {
		internalError(w, "read updated workout", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) deleteWorkout(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validID(id) {
		writeError(w, http.StatusBadRequest, "invalid workout id")
		return
	}
	result, err := s.db.ExecContext(r.Context(), `DELETE FROM workouts WHERE id = $1 AND user_id = $2`, id, userID(r))
	if err != nil {
		internalError(w, "delete workout", err)
		return
	}
	count, err := result.RowsAffected()
	if err != nil {
		internalError(w, "delete workout", err)
		return
	}
	if count == 0 {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validateWorkout(input workoutInput) (time.Time, error) {
	started, err := time.Parse(time.RFC3339, input.StartedAt)
	if err != nil {
		return time.Time{}, errors.New("startedAt must use RFC3339 format")
	}
	if input.DurationMinutes < 0 || input.DurationMinutes > 1440 {
		return time.Time{}, errors.New("durationMinutes must be between 0 and 1440")
	}
	if len(input.Notes) > 2000 {
		return time.Time{}, errors.New("notes must not exceed 2000 characters")
	}
	seen := make(map[string]bool, len(input.Exercises))
	for i := range input.Exercises {
		exercise := &input.Exercises[i]
		if !validID(exercise.ExerciseID) || seen[strings.ToLower(exercise.ExerciseID)] {
			return time.Time{}, errors.New("each exerciseId must be a unique UUID")
		}
		seen[strings.ToLower(exercise.ExerciseID)] = true
		if exercise.Position <= 0 {
			exercise.Position = i + 1
		}
		if len(exercise.Sets) > 100 {
			return time.Time{}, errors.New("an exercise may contain at most 100 sets")
		}
		for _, set := range exercise.Sets {
			if set.Repetitions < 1 || set.Repetitions > 1000 || set.WeightKG < 0 || set.WeightKG > 1000 {
				return time.Time{}, errors.New("each set needs repetitions 1..1000 and weightKg 0..1000")
			}
		}
	}
	return started, nil
}

func insertWorkoutExercises(r *http.Request, tx *sql.Tx, ownerID, workoutID string, exercises []workoutExerciseInput) error {
	for index, exercise := range exercises {
		var owns bool
		err := tx.QueryRowContext(r.Context(), `
			SELECT EXISTS(SELECT 1 FROM exercises WHERE id = $1 AND user_id = $2 AND is_archived = false)`,
			exercise.ExerciseID, ownerID).Scan(&owns)
		if err != nil {
			return errors.New("could not validate exercise ownership")
		}
		if !owns {
			return errors.New("exerciseId does not belong to the current user")
		}
		position := exercise.Position
		if position <= 0 {
			position = index + 1
		}
		var workoutExerciseID string
		err = tx.QueryRowContext(r.Context(), `
			INSERT INTO workout_exercises (workout_id, exercise_id, position)
			VALUES ($1, $2, $3) RETURNING id::text`, workoutID, exercise.ExerciseID, position).Scan(&workoutExerciseID)
		if err != nil {
			return errors.New("exercise positions must be unique")
		}
		for setIndex, set := range exercise.Sets {
			if _, err := tx.ExecContext(r.Context(), `
				INSERT INTO sets (workout_exercise_id, set_number, repetitions, weight_kg)
				VALUES ($1, $2, $3, $4)`, workoutExerciseID, setIndex+1, set.Repetitions, set.WeightKG); err != nil {
				return errors.New("could not save exercise sets")
			}
		}
	}
	return nil
}

func (s *Server) workoutByID(r *http.Request, ownerID, id string) (workoutDTO, error) {
	var item workoutDTO
	err := s.db.QueryRowContext(r.Context(), `
		SELECT id::text, started_at, duration_minutes, notes, created_at, updated_at
		FROM workouts WHERE id = $1 AND user_id = $2`, id, ownerID).
		Scan(&item.ID, &item.StartedAt, &item.DurationMinutes, &item.Notes, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return item, err
	}
	item.Exercises = make([]workoutExerciseDTO, 0)
	rows, err := s.db.QueryContext(r.Context(), `
		SELECT we.id::text, e.id::text, e.name, we.position,
		       set_row.id::text, set_row.set_number, set_row.repetitions, set_row.weight_kg
		FROM workout_exercises we
		JOIN exercises e ON e.id = we.exercise_id
		LEFT JOIN sets set_row ON set_row.workout_exercise_id = we.id
		WHERE we.workout_id = $1
		ORDER BY we.position, set_row.set_number`, id)
	if err != nil {
		return item, err
	}
	defer rows.Close()
	byRelation := make(map[string]int)
	for rows.Next() {
		var relationID, exerciseID, name string
		var position int
		var setID sql.NullString
		var setNumber, repetitions sql.NullInt64
		var weightKG sql.NullFloat64
		if err := rows.Scan(&relationID, &exerciseID, &name, &position, &setID, &setNumber, &repetitions, &weightKG); err != nil {
			return item, err
		}
		index, exists := byRelation[relationID]
		if !exists {
			index = len(item.Exercises)
			byRelation[relationID] = index
			item.Exercises = append(item.Exercises, workoutExerciseDTO{
				ID: relationID, ExerciseID: exerciseID, Name: name, Position: position, Sets: make([]setDTO, 0),
			})
		}
		if setID.Valid {
			item.Exercises[index].Sets = append(item.Exercises[index].Sets, setDTO{
				ID: setID.String, SetNumber: int(setNumber.Int64), Repetitions: int(repetitions.Int64), WeightKG: weightKG.Float64,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return item, err
	}
	return item, nil
}
