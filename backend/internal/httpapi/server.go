package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"example.com/mirea/training-diary/internal/auth"
)

type contextKey struct{}

type Server struct {
	db        *sql.DB
	jwtSecret []byte
	mux       *http.ServeMux
}

func New(db *sql.DB, jwtSecret []byte) http.Handler {
	s := &Server{db: db, jwtSecret: jwtSecret, mux: http.NewServeMux()}
	s.routes()
	return s.recover(s.mux)
}

func (s *Server) routes() {
	s.mux.Handle("GET /diary", s.protected(http.HandlerFunc(s.diary)))
	s.mux.Handle("PUT /diary", s.protected(http.HandlerFunc(s.diary)))
	s.mux.HandleFunc("GET /health", s.health)
	s.mux.HandleFunc("POST /auth/register", s.register)
	s.mux.HandleFunc("POST /auth/login", s.login)
	s.mux.Handle("GET /me", s.protected(http.HandlerFunc(s.me)))

	s.mux.Handle("GET /exercises", s.protected(http.HandlerFunc(s.listExercises)))
	s.mux.Handle("POST /exercises", s.protected(http.HandlerFunc(s.createExercise)))
	s.mux.Handle("GET /exercises/{id}", s.protected(http.HandlerFunc(s.getExercise)))
	s.mux.Handle("PATCH /exercises/{id}", s.protected(http.HandlerFunc(s.updateExercise)))
	s.mux.Handle("DELETE /exercises/{id}", s.protected(http.HandlerFunc(s.deleteExercise)))

	s.mux.Handle("GET /workouts", s.protected(http.HandlerFunc(s.listWorkouts)))
	s.mux.Handle("POST /workouts", s.protected(http.HandlerFunc(s.createWorkout)))
	s.mux.Handle("GET /workouts/{id}", s.protected(http.HandlerFunc(s.getWorkout)))
	s.mux.Handle("PUT /workouts/{id}", s.protected(http.HandlerFunc(s.updateWorkout)))
	s.mux.Handle("DELETE /workouts/{id}", s.protected(http.HandlerFunc(s.deleteWorkout)))
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.db.PingContext(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) protected(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeError(w, http.StatusUnauthorized, "bearer token required")
			return
		}
		userID, err := auth.Parse(parts[1], s.jwtSecret)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		ctx := context.WithValue(r.Context(), contextKey{}, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func userID(r *http.Request) string {
	id, _ := r.Context().Value(contextKey{}).(string)
	return id
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request must contain one JSON value")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func badRequest(w http.ResponseWriter, err error) {
	writeError(w, http.StatusBadRequest, err.Error())
}

func (s *Server) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("panic while serving %s %s: %v", r.Method, r.URL.Path, recovered)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func internalError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func notFoundOrInternal(w http.ResponseWriter, operation string, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	internalError(w, operation, err)
}

func validID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for i, char := range value {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if char != '-' {
				return false
			}
			continue
		}
		if !(char >= '0' && char <= '9' || char >= 'a' && char <= 'f' || char >= 'A' && char <= 'F') {
			return false
		}
	}
	return true
}
