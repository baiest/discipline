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

	db.SetMaxOpenConns(1)

	// Normalize tasks timestamps
	rows, err := db.Query(`SELECT id, due_at, completed_at, reminded_at, created_at, updated_at FROM tasks`)
	if err != nil {
		log.Fatal(err)
	}

	type taskRow struct {
		id          int64
		dueAt       sql.NullTime
		completedAt sql.NullTime
		remindedAt  sql.NullTime
		createdAt   sql.NullTime
		updatedAt   sql.NullTime
	}

	var tasks []taskRow
	for rows.Next() {
		var t taskRow
		if err := rows.Scan(&t.id, &t.dueAt, &t.completedAt, &t.remindedAt, &t.createdAt, &t.updatedAt); err != nil {
			log.Fatal(err)
		}
		tasks = append(tasks, t)
	}
	rows.Close()

	taskCount := 0
	for _, t := range tasks {
		_, err := db.Exec(
			`UPDATE tasks SET due_at=?, completed_at=?, reminded_at=?, created_at=?, updated_at=? WHERE id=?`,
			nullUTC(t.dueAt), nullUTC(t.completedAt), nullUTC(t.remindedAt),
			nullUTC(t.createdAt), nullUTC(t.updatedAt), t.id,
		)
		if err != nil {
			log.Printf("task %d: %v", t.id, err)
			continue
		}
		taskCount++
	}
	fmt.Printf("normalized %d task(s)\n", taskCount)

	// Normalize users timestamps
	urows, err := db.Query(`SELECT id, created_at, updated_at FROM users`)
	if err != nil {
		log.Fatal(err)
	}

	type userRow struct {
		id        int64
		createdAt sql.NullTime
		updatedAt sql.NullTime
	}

	var users []userRow
	for urows.Next() {
		var u userRow
		if err := urows.Scan(&u.id, &u.createdAt, &u.updatedAt); err != nil {
			log.Fatal(err)
		}
		users = append(users, u)
	}
	urows.Close()

	userCount := 0
	for _, u := range users {
		_, err := db.Exec(
			`UPDATE users SET created_at=?, updated_at=? WHERE id=?`,
			nullUTC(u.createdAt), nullUTC(u.updatedAt), u.id,
		)
		if err != nil {
			log.Printf("user %d: %v", u.id, err)
			continue
		}
		userCount++
	}
	fmt.Printf("normalized %d user(s)\n", userCount)

	// Normalize progress timestamps
	prows, err := db.Query(`SELECT id, created_at FROM progress`)
	if err != nil {
		log.Fatal(err)
	}

	type progressRow struct {
		id        int64
		createdAt sql.NullTime
	}

	var progress []progressRow
	for prows.Next() {
		var p progressRow
		if err := prows.Scan(&p.id, &p.createdAt); err != nil {
			log.Fatal(err)
		}
		progress = append(progress, p)
	}
	prows.Close()

	progressCount := 0
	for _, p := range progress {
		_, err := db.Exec(
			`UPDATE progress SET created_at=? WHERE id=?`,
			nullUTC(p.createdAt), p.id,
		)
		if err != nil {
			log.Printf("progress %d: %v", p.id, err)
			continue
		}
		progressCount++
	}
	fmt.Printf("normalized %d progress row(s)\n", progressCount)
}

func nullUTC(t sql.NullTime) any {
	if !t.Valid {
		return nil
	}
	return t.Time.UTC().Format(time.RFC3339)
}
