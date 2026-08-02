package handler

import (
	"net/http"
	"text/template"
)

func (h NotesHandler) Home(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/home.html"))

	notes, err := h.GetAllNotes()
	if err != nil {
		http.Error(w, "Failed to get notes", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, notes)
}
