// functions for database-related functions
package services

import (
	"fmt"
	"time"
	"log"
	"database/sql"
	_ "modernc.org/sqlite"
)

func DatabaseNew(path string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)

	// open database
	db, err = sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	// check if server works or nah
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	// create tables
	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS resource_monitor (cpu_percent FLOAT, mem_percent FLOAT, disk_percent FLOAT);"); err != nil {
		log.Fatalf("Error creating table: %v", err)
	}
	
	if _, err = db.Exec("CREATE TABLE IF NOT EXISTS admins (username TEXT, password TEXT);"); err != nil {
		log.Fatalf("Error creating table: %v", err)
	}

	if _, err = db.Exec("CREATE TABLE IF NOT EXISTS programs (id TEXT, name TEXT, directory TEXT, task TEXT, command TEXT, startup INT, status INT);"); err != nil {
		log.Fatalf("Error creating table: %v", err)
	}

	if _, err = db.Exec("CREATE TABLE IF NOT EXISTS tasks (id TEXT, name TEXT, directory TEXT, commands TEXT, startup INT, status INT);"); err != nil {
		log.Fatalf("Error creating table: %v", err)
	}

	return db, nil
}