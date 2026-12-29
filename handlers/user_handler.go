package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"notes-app/config"
	"notes-app/models"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

const (
	maxUserNameLen  = 100
	maxUserEmailLen = 150
	maxPasswordByte = 72
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid input")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)

	switch {
	case req.Name == "":
		writeError(w, http.StatusBadRequest, "Name is required")
		return
	case utf8.RuneCountInString(req.Name) > maxUserNameLen:
		writeError(w, http.StatusBadRequest, "Name must be at most 100 characters")
		return
	case req.Email == "":
		writeError(w, http.StatusBadRequest, "Email is required")
		return
	case utf8.RuneCountInString(req.Email) > maxUserEmailLen:
		writeError(w, http.StatusBadRequest, "Email must be at most 150 characters")
		return
	case req.Password == "":
		writeError(w, http.StatusBadRequest, "Password is required")
		return
	case len(req.Password) > maxPasswordByte:
		writeError(w, http.StatusBadRequest, "Password must be at most 72 bytes")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password), bcrypt.DefaultCost,
	)
	if err != nil {
		log.Printf("password hashing failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Password hashing failed")
		return
	}

	var user models.User
	err = config.DB.QueryRow(
		`INSERT INTO users(name, email, password_hash)
		 VALUES($1, $2, $3)
		 RETURNING id, name, email, created_at`,
		req.Name, req.Email, string(hashedPassword),
	).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			writeError(w, http.StatusConflict, "Email already exists")
			return
		}
		log.Printf("create user failed: %v", err)
		writeError(w, http.StatusInternalServerError, "User creation failed")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(
		`SELECT id, name, email, created_at FROM users ORDER BY id`,
	)
	if err != nil {
		log.Printf("get users query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Database error")
		return
	}
	defer rows.Close()

	users := []models.User{}

	for rows.Next() {
		var user models.User
		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.CreatedAt,
		); err != nil {
			log.Printf("get users scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "Data scan failed")
			return
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		log.Printf("get users iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Database error")
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var user models.User
	err = config.DB.QueryRow(
		`SELECT id, name, email, created_at
		 FROM users WHERE id = $1`,
		id,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "User not found")
		return
	}

	if err != nil {
		log.Printf("get user by id failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Database error")
		return
	}

	writeJSON(w, http.StatusOK, user)
}
