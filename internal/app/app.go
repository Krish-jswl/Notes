package app

import (
	"database/sql"
	"log"
)

type NotesApp struct {
    DB *sql.DB
	Logger *log.Logger
}
