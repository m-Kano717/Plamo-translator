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
	return db, nil
}
