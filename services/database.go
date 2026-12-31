// functions for database-related functions
package services

import (
	"fmt"
	"time"
	"database/sql"
	_ "modernc.org/sqlite"
)

const createTableScheme = `
CREATE TABLE IF NOT EXISTS resource_monitor (
	cpu_percent REAL,
	mem_percent REAL,
	disk_percent REAL
);

CREATE TABLE IF NOT EXISTS admins (
	username TEXT PRIMARY KEY,
	password TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY,
	username TEXT NOT NULL,
	expires_at INTEGER NOT NULL,
	created_at INTEGER NOT NULL,
);

CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS programs (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	directory TEXT,
	task TEXT,
	command TEXT,
	startup INTEGER DEFAULT 0,
	status INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS tasks (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	directory TEXT,
	commands TEXT,
	startup INTEGER DEFAULT 0,
	status INTEGER DEFAULT 0
);
`
func DatabaseCreate(path string) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("Error opening database: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("Error pinging database: %w", err)
	}

	if _, err := db.Exec(createTableScheme); err != nil {
		db.Close()
		return nil, fmt.Errorf("Error creating tables: %w", err)
	}

	return db, nil
}