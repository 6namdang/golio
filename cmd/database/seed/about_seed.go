package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Open the same DB file you used in migrations
	db, err := sql.Open("sqlite3", "./db.sqlite")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Insert some seed data
	_, err = db.Exec(`
		INSERT INTO blogs (title, body) VALUES
		("Hello World", "This is my first seeded post"),
		("Markdown Example", "# Heading\nThis is markdown content with **bold** text"),
		("Image Test", "Here is an image: ![alt text](https://example.com/image.png)");
	`)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✅ Seed data inserted successfully!")
}
