package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Krish-jswl/notes/internal/app"
	"github.com/Krish-jswl/notes/internal/model"
)

type NotesHandler struct {
	App app.NotesApp
}

func (h NotesHandler) CreateNote(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var newNote model.Note

	err := json.NewDecoder(r.Body).Decode(&newNote)
	if err != nil {
		http.Error(w, "Failed to decode from response body", http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	if newNote.Title == "" || newNote.Content == "" {
		h.App.Logger.Println("validation failed: empty fields")
		http.Error(w, "Title and Content required", http.StatusBadRequest)
		return
	}

	query := `
		INSERT INTO notes (title, content)
		VALUES ($1, $2)
		RETURNING id, created_time
`
	err = h.App.DB.QueryRow(query, newNote.Title, newNote.Content).Scan(&newNote.ID, &newNote.CreatedTime)
	if err != nil {
		h.App.Logger.Println("DB insert failed:", err)
		http.Error(w, "Failed to insert note", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.App.Logger.Println("CreatedNote called")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newNote)

}

func (h NotesHandler) GetNotes(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	notes := []model.Note{}

	query := `
SELECT id, title, content, created_time
FROM notes
ORDER BY created_time DESC;
`
	rows, err := h.App.DB.Query(query)
	if err != nil {
		h.App.Logger.Println("DB get all failed", err)
		http.Error(w, "Failed to get all notes", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var note model.Note

		err := rows.Scan(
			&note.ID,
			&note.Title,
			&note.Content,
			&note.CreatedTime,
		)
		if err != nil {
			h.App.Logger.Println("Scan failed:", err)
			http.Error(w, "Failed to read notes", http.StatusInternalServerError)
			return
		}

		notes = append(notes, note)
	}

	if err := rows.Err(); err != nil {
		h.App.Logger.Println("Rows error:", err)
		http.Error(w, "Error reading rows", http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	h.App.Logger.Println("GetNotes called")
	json.NewEncoder(w).Encode(notes)

}

func (h NotesHandler) GetNote(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid note ID format", http.StatusBadRequest)
		return
	}

	var note model.Note
	query := `SELECT id, title, content, created_time FROM notes WHERE id = $1`

	err = h.App.DB.QueryRow(query, id).Scan(
		&note.ID,
		&note.Title,
		&note.Content,
		&note.CreatedTime,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Note not found", http.StatusNotFound)
			return
		} else {
			h.App.Logger.Println("Database error: ", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.App.Logger.Println("GetNote called")
	json.NewEncoder(w).Encode(note)
}

func (h NotesHandler) UpdateNote(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid note ID format", http.StatusBadRequest)
		return
	}

	var note model.Note
	err = json.NewDecoder(r.Body).Decode(&note)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	query := `UPDATE notes SET title = $1, content = $2 WHERE id = $3`

	result, err := h.App.DB.Exec(query, note.Title, note.Content, id)
	if err != nil {
		h.App.Logger.Println("Database error during update:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		h.App.Logger.Println("Error checking rows affected")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Note not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "Note updated successfully"}`))
}

func (h NotesHandler) DeleteNote(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid note ID format", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM notes WHERE id = $1`

	result, err := h.App.DB.Exec(query, id)
	if err != nil {
		h.App.Logger.Println("Database error during deletion:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		h.App.Logger.Println("Error checking rows affected:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Note not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "Note deleted successfully"}`))
}
