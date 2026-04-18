package internal

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
)

func (app *NotesApp) CreateNote(w http.ResponseWriter, r *http.Request) {
	app.Logger.Println("Incoming request:", r.Method, r.URL.Path)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var newNote Note

	err := json.NewDecoder(r.Body).Decode(&newNote)
	if err != nil {
		http.Error(w, "Failed to decode from response body", http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	if newNote.Title == "" || newNote.Content == "" {
		app.Logger.Println("validation failed: empty fields")
		http.Error(w, "Title and Content required", http.StatusBadRequest)
		return
	}

	query := `
INSERT INTO notes (title, content)
VALUES ($1, $2)
RETURNING id, created_time
`
	err = app.DB.QueryRow(query, newNote.Title, newNote.Content).Scan(&newNote.ID, &newNote.CreatedTime)
	if err != nil {
		app.Logger.Println("DB insert failed:", err)
		http.Error(w, "Failed to insert note", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	app.Logger.Println("CreatedNote called")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newNote)

}

func (app *NotesApp) GetNotes(w http.ResponseWriter, r *http.Request) {
	app.Logger.Println("Incoming request:", r.Method, r.URL.Path)

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	notes := []Note{}

	query := `
SELECT id, title, content, created_time
FROM notes
ORDER BY created_time DESC;
`
	rows, err := app.DB.Query(query)
	if err != nil {
		app.Logger.Println("DB get all failed", err)
		http.Error(w, "Failed to get all notes", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var note Note

		err := rows.Scan(
			&note.ID,
			&note.Title,
			&note.Content,
			&note.CreatedTime,
		)
		if err != nil {
			app.Logger.Println("Scan failed:", err)
			http.Error(w, "Failed to read notes", http.StatusInternalServerError)
			return
		}

		notes = append(notes, note)
	}

	if err := rows.Err(); err != nil {
		app.Logger.Println("Rows error:", err)
		http.Error(w, "Error reading rows", http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	app.Logger.Println("GetNotes called")
	json.NewEncoder(w).Encode(notes)

}

func (app *NotesApp) GetNote(w http.ResponseWriter, r *http.Request) {
	app.Logger.Println("Incoming request:", r.Method, r.URL.Path)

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

	var note Note
	query := `SELECT id, title, content, created_time FROM notes WHERE id = $1`

	err = app.DB.QueryRow(query, id).Scan(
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
			app.Logger.Println("Database error: ", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	app.Logger.Println("GetNote called")
	json.NewEncoder(w).Encode(note)
}

func (app *NotesApp) UpdateNote(w http.ResponseWriter, r *http.Request) {
	app.Logger.Println("Incoming request:", r.Method, r.URL.Path)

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

	var note Note
	err = json.NewDecoder(r.Body).Decode(&note)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	query := `UPDATE notes SET title = $1, content = $2 WHERE id = $3`

	result, err := app.DB.Exec(query, note.Title, note.Content, id)
	if err != nil {
		app.Logger.Println("Database error during update:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		app.Logger.Println("Error checking rows affected")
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

func (app *NotesApp) DeleteNote(w http.ResponseWriter, r *http.Request) {
	app.Logger.Println("Incoming request:", r.Method, r.URL.Path)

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

	result, err := app.DB.Exec(query, id)
	if err != nil {
		app.Logger.Println("Database error during deletion:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		app.Logger.Println("Error checking rows affected:", err)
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
