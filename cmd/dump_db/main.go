package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "discipline.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT id, title, due_at, reminded_at FROM tasks")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var title string
		var due_at sql.NullTime
		var reminded_at sql.NullTime

		if err := rows.Scan(&id, &title, &due_at, &reminded_at); err != nil {
			log.Fatal(err)
		}

		fmt.Printf("ID: %v | Title: %v | Due: %v | Reminded: %v\n", id, title, due_at.Time.Format(time.RFC3339), reminded_at.Time.Format(time.RFC3339))
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Current time.Now(): %v\n", time.Now().Format(time.RFC3339))
}
