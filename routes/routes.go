package routes

import (
	"net/http"

	"notes-app/handlers"
)

func SetupRoutes() *http.ServeMux {

	mux := http.NewServeMux()

	// User routes
	mux.HandleFunc("POST /users", handlers.CreateUser)
	mux.HandleFunc("GET /users", handlers.GetUsers)
	mux.HandleFunc("GET /users/{id}", handlers.GetUserByID)

	// Notes routes
	mux.HandleFunc("POST /notes", handlers.CreateNote)
	mux.HandleFunc("GET /notes", handlers.GetNotes)
	mux.HandleFunc("GET /notes/{id}", handlers.GetNoteByID)
	mux.HandleFunc("PUT /notes/{id}", handlers.UpdateNote)
	mux.HandleFunc("DELETE /notes/{id}", handlers.DeleteNote)

	return mux
}
