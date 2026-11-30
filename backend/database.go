package main

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

func initDB() (*sql.DB, error) {
	var err = os.MkdirAll("data", 0755)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "data/translator.db")
	if err != nil {
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS translation_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source_text TEXT NOT NULL,
			translated_text TEXT NOT NULL,
			source_language TEXT NOT NULL,
			target_language TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		return nil, err
	}
	return db, nil
}
