package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"codeberg.org/Krish-jswl/notes/internal"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	l := log.New(os.Stdout, "notes-api ", log.LstdFlags)

	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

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

	app := &internal.NotesApp{
		DB: db,
		Logger: l,
	}

	sm := http.NewServeMux()


	sm.HandleFunc("POST /api/notes", app.CreateNote)
	sm.HandleFunc("GET /api/getnotes/", app.GetNotes)
	sm.HandleFunc("GET /api/getnote/{id}", app.GetNote)
	sm.HandleFunc("PUT /api/notes/{id}", app.UpdateNote)
	sm.HandleFunc("DELETE /api/notes/{id}", app.DeleteNote)

	s := &http.Server{
		Addr: ":8000",
		Handler: sm,
	}
	app.Logger.Println("starting server at port :8000 ....")

	err = s.ListenAndServe()
	if err != nil {
		l.Fatal(err)
		return
	}
}
