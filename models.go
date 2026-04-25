package main

import (
	"database/sql"
	"log"
)

func Models(db *sql.DB) {
	query := `
	CREATE TABLE IF NOT EXISTS todos (
		id serial PRIMARY KEY,
		title VARCHAR(225),
		action BOOLEAN DEFAULT FALSE,
		createdAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updatedAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("successfully created database")
}
