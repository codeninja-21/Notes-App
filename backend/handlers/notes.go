package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"notes-backend/database"
	"notes-backend/middleware"
	"notes-backend/models"
	"strconv"

	"github.com/gorilla/mux"
)

func CreateNote(w http.ResponseWriter, r *http.Request) {
	// Handle OPTIONS request for CORS preflight
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	userID := r.Context().Value(middleware.UserIDKey).(int)

	var req models.CreateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Invalid request body"})
		return
	}

	if req.Title == "" || req.Content == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Title and content are required"})
		return
	}

	var note models.Note
	query := `INSERT INTO notes (user_id, title, content, image_url) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id, user_id, title, content, image_url, created_at, updated_at`
	
	err := database.DB.QueryRow(query, userID, req.Title, req.Content, req.ImageURL).
		Scan(&note.ID, &note.UserID, &note.Title, &note.Content, &note.ImageURL, &note.CreatedAt, &note.UpdatedAt)
	
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Error creating note"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.SuccessResponse{
		Message: "Note created successfully",
		Data:    note,
	})
}

func GetNotes(w http.ResponseWriter, r *http.Request) {
	// Handle OPTIONS request for CORS preflight
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Get authenticated user ID from context
	userID := r.Context().Value(middleware.UserIDKey).(int)

	query := `SELECT n.id, n.user_id, n.title, n.content, n.image_url, n.created_at, n.updated_at, u.username 
		FROM notes n 
		JOIN users u ON n.user_id = u.id 
		WHERE n.user_id = $1
		ORDER BY n.created_at DESC`
	
	rows, err := database.DB.Query(query, userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Error fetching notes"})
		return
	}
	defer rows.Close()

	notes := []models.Note{}
	for rows.Next() {
		var note models.Note
		err := rows.Scan(&note.ID, &note.UserID, &note.Title, &note.Content, &note.ImageURL, 
			&note.CreatedAt, &note.UpdatedAt, &note.Username)
		if err != nil {
			continue
		}
		notes = append(notes, note)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(notes)
}

func GetNoteByID(w http.ResponseWriter, r *http.Request) {
	// Handle OPTIONS request for CORS preflight
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Get authenticated user ID from context
	userID := r.Context().Value(middleware.UserIDKey).(int)

	vars := mux.Vars(r)
	noteID, err := strconv.Atoi(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Invalid note ID"})
		return
	}

	var note models.Note
	query := `SELECT n.id, n.user_id, n.title, n.content, n.image_url, n.created_at, n.updated_at, u.username 
		FROM notes n 
		JOIN users u ON n.user_id = u.id 
		WHERE n.id = $1 AND n.user_id = $2`
	
	err = database.DB.QueryRow(query, noteID, userID).Scan(&note.ID, &note.UserID, &note.Title, 
		&note.Content, &note.ImageURL, &note.CreatedAt, &note.UpdatedAt, &note.Username)
	
	if err == sql.ErrNoRows {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Note not found or you don't have permission to view it"})
		return
	} else if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Error fetching note"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(note)
}

func DeleteNote(w http.ResponseWriter, r *http.Request) {
	// Handle OPTIONS request for CORS preflight
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	userID := r.Context().Value(middleware.UserIDKey).(int)
	vars := mux.Vars(r)
	noteID, err := strconv.Atoi(vars["id"])
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Invalid note ID"})
		return
	}

	// Check if note exists and belongs to user
	var ownerID int
	query := `SELECT user_id FROM notes WHERE id = $1`
	err = database.DB.QueryRow(query, noteID).Scan(&ownerID)
	
	if err == sql.ErrNoRows {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Note not found"})
		return
	} else if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Database error"})
		return
	}

	if ownerID != userID {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "You don't have permission to delete this note"})
		return
	}

	// Delete note
	deleteQuery := `DELETE FROM notes WHERE id = $1`
	_, err = database.DB.Exec(deleteQuery, noteID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{Error: "Error deleting note"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(models.SuccessResponse{
		Message: "Note deleted successfully",
	})
}
