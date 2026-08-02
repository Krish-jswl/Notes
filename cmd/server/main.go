package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Krish-jswl/notes/internal/app"
	handler "github.com/Krish-jswl/notes/internal/handlers"
	"github.com/Krish-jswl/notes/internal/middleware"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	l := log.New(os.Stdout, "notes-api ", log.LstdFlags)

	conn := os.Getenv("DB_CONN")

	db, err := sql.Open("postgres", conn)
	if err != nil {
		l.Fatal("Failed to connect to database", err)
	}

	defer db.Close()

	err = db.Ping()
	if err != nil {
		l.Fatal("Failed to ping database", err)
	}
	fmt.Println("Successfully connected to database")

	application := &app.NotesApp{
		DB: db,
		Logger: l,
	}

	h := &handler.NotesHandler{
		App: *application,
	}

	sm := http.NewServeMux()

	sm.HandleFunc("GET /", h.Home)

	sm.HandleFunc("POST /api/notes", h.CreateNote)
	sm.HandleFunc("GET /api/getnotes", h.GetNotes)
	sm.HandleFunc("GET /api/getnote/{id}", h.GetNote)
	sm.HandleFunc("PUT /api/note/{id}", h.UpdateNote)
	sm.HandleFunc("DELETE /api/note/{id}", h.DeleteNote)

	wrapped := middleware.Logging(l)(sm)

	s := &http.Server{
		Addr:    ":8000",
		Handler: wrapped,
	}

	application.Logger.Println("starting server at port :8000 ....")


	err = s.ListenAndServe()
	if err != nil {
		l.Fatal(err)
		return
	}
}
