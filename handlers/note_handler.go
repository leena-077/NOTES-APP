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
)

const maxNoteTitleLen = 200

func CreateNote(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var note models.Note
	if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid input")
		return
	}

	note.Title = strings.TrimSpace(note.Title)

	switch {
	case note.UserID <= 0:
		writeError(w, http.StatusBadRequest, "Valid user_id is required")
		return
	case note.Title == "":
		writeError(w, http.StatusBadRequest, "Title is required")
		return
	case utf8.RuneCountInString(note.Title) > maxNoteTitleLen:
		writeError(w, http.StatusBadRequest, "Title must be at most 200 characters")
		return
	}

	err := config.DB.QueryRow(
		`INSERT INTO notes(user_id, title, content)
		 VALUES($1, $2, $3)
		 RETURNING id, created_at, updated_at`,
		note.UserID, note.Title, note.Content,
	).Scan(
		&note.ID,
		&note.CreatedAt,
		&note.UpdatedAt,
	)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" {
			writeError(w, http.StatusBadRequest, "Referenced user does not exist")
			return
		}
		log.Printf("create note failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Note creation failed")
		return
	}

	writeJSON(w, http.StatusCreated, note)
}

func GetNotes(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(
		`SELECT id, user_id, title, COALESCE(content, ''),
		 created_at, updated_at
		 FROM notes ORDER BY id`,
	)
	if err != nil {
		log.Printf("get notes query failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Database error")
		return
	}
	defer rows.Close()

	notes := []models.Note{}

	for rows.Next() {
		var note models.Note
		if err := rows.Scan(
			&note.ID,
			&note.UserID,
			&note.Title,
			&note.Content,
			&note.CreatedAt,
			&note.UpdatedAt,
		); err != nil {
			log.Printf("get notes scan failed: %v", err)
			writeError(w, http.StatusInternalServerError, "Data scan failed")
			return
		}
		notes = append(notes, note)
	}

	if err := rows.Err(); err != nil {
		log.Printf("get notes iteration failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Database error")
		return
	}

	writeJSON(w, http.StatusOK, notes)
}

func GetNoteByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid note ID")
		return
	}

	var note models.Note
	err = config.DB.QueryRow(
		`SELECT id, user_id, title, COALESCE(content, ''),
		 created_at, updated_at
		 FROM notes WHERE id = $1`,
		id,
	).Scan(
		&note.ID,
		&note.UserID,
		&note.Title,
		&note.Content,
		&note.CreatedAt,
		&note.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Note not found")
		return
	}

	if err != nil {
		log.Printf("get note by id failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Database error")
		return
	}

	writeJSON(w, http.StatusOK, note)
}

func UpdateNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid note ID")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var note models.Note
	if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid input")
		return
	}

	note.Title = strings.TrimSpace(note.Title)

	switch {
	case note.Title == "":
		writeError(w, http.StatusBadRequest, "Title is required")
		return
	case utf8.RuneCountInString(note.Title) > maxNoteTitleLen:
		writeError(w, http.StatusBadRequest, "Title must be at most 200 characters")
		return
	}

	err = config.DB.QueryRow(
		`UPDATE notes
		 SET title = $1,
		     content = $2,
		     updated_at = CURRENT_TIMESTAMP
		 WHERE id = $3
		 RETURNING id, user_id, title, COALESCE(content, ''),
		           created_at, updated_at`,
		note.Title, note.Content, id,
	).Scan(
		&note.ID,
		&note.UserID,
		&note.Title,
		&note.Content,
		&note.CreatedAt,
		&note.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Note not found")
		return
	}

	if err != nil {
		log.Printf("update note failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Update failed")
		return
	}

	writeJSON(w, http.StatusOK, note)
}

func DeleteNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid note ID")
		return
	}

	result, err := config.DB.Exec(
		`DELETE FROM notes WHERE id = $1`,
		id,
	)
	if err != nil {
		log.Printf("delete note failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Delete failed")
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		log.Printf("delete note rows affected failed: %v", err)
		writeError(w, http.StatusInternalServerError, "Database error")
		return
	}

	if affected == 0 {
		writeError(w, http.StatusNotFound, "Note not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Note deleted successfully",
	})
}
