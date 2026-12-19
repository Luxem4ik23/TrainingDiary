package httpapi

import (
	"database/sql"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"example.com/mirea/training-diary/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	AccessToken string  `json:"accessToken"`
	TokenType   string  `json:"tokenType"`
	ExpiresIn   int     `json:"expiresIn"`
	User        userDTO `json:"user"`
}

type userDTO struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if err := decodeJSON(w, r, &input); err != nil {
		badRequest(w, err)
		return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if _, err := mail.ParseAddress(input.Email); err != nil || len(input.Email) > 254 {
		writeError(w, http.StatusBadRequest, "valid email is required")
		return
	}
	if len(input.Password) < 8 || len(input.Password) > 72 {
		writeError(w, http.StatusBadRequest, "password must contain 8 to 72 bytes")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		internalError(w, "hash password", err)
		return
	}
	var user userDTO
	err = s.db.QueryRowContext(r.Context(), `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id::text, email, created_at`, input.Email, string(hash)).Scan(&user.ID, &user.Email, &user.CreatedAt)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			writeError(w, http.StatusConflict, "email is already registered")
			return
		}
		internalError(w, "create user", err)
		return
	}
	s.sendAuthResponse(w, user)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input credentials
	if err := decodeJSON(w, r, &input); err != nil {
		badRequest(w, err)
		return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	var user userDTO
	var passwordHash string
	err := s.db.QueryRowContext(r.Context(), `
		SELECT id::text, email, password_hash, created_at
		FROM users WHERE email = $1`, input.Email).
		Scan(&user.ID, &user.Email, &passwordHash, &user.CreatedAt)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "email or password is incorrect")
		return
	}
	s.sendAuthResponse(w, user)
}

func (s *Server) sendAuthResponse(w http.ResponseWriter, user userDTO) {
	const lifetime = 24 * time.Hour
	token, err := auth.Issue(user.ID, s.jwtSecret, lifetime)
	if err != nil {
		internalError(w, "issue access token", err)
		return
	}
	writeJSON(w, http.StatusOK, authResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int(lifetime.Seconds()),
		User:        user,
	})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	var user userDTO
	err := s.db.QueryRowContext(r.Context(), `
		SELECT id::text, email, created_at FROM users WHERE id = $1`, userID(r)).
		Scan(&user.ID, &user.Email, &user.CreatedAt)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusUnauthorized, "user no longer exists")
		return
	}
	if err != nil {
		internalError(w, "get current user", err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}
