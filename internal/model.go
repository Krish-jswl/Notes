package internal

import (
	"database/sql"
	"log"
	"time"
)

type Note struct {
	ID int `json:"id"`
	Title string `json:"title"`
	Content string `json:"content"`
	CreatedTime time.Time `json:"created_time"`
}

type NotesApp struct {
    DB *sql.DB
	Logger *log.Logger
}
