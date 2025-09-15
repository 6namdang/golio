package main

import (
	"database/sql"
	"log"

	"github.com/6namdang/golio/internal/migrations"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", "./db.sqlite")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := migrations.Up(db); err != nil {
		log.Fatal(err)
	}

	log.Println("Migration up applied successfully.")
}
