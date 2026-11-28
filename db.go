package main

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func initDB() error {
	var err error
	db, err = sql.Open("sqlite", "urls.db")
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1) // SQLite allows one writer at a time

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS urls (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	code         TEXT UNIQUE,
	original_url TEXT NOT NULL,
	user_id      INTEGER NOT NULL REFERENCES users(id),
	clicks       INTEGER NOT NULL DEFAULT 0,
	created_at   DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)	
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		email         TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at    DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	return err
}