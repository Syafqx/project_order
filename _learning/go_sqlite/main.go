package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite" // the _ means "import for side effects only"
)


func main() {
	dsn :=
		"file:lazart.db" +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	query := `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			email TEXT,
			age INTEGER CHECK(age >= 18),
			created_at TEXT DEFAULT CURRENT_TIMESTAMP
		);
	`

	_, err = db.Exec(query)
    if err != nil {
        log.Fatal("Failed to create users table:", err)
    }

    log.Println("Users table created successfully!")
}