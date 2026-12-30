// provides functions for program management
// programs(id TEXT, directory TEXT, command TEXT, status int, startup INT)
// status: 1 = running, 0 = not running
// startup: 1 = starts on startup, 0 = doesnt
package services

import (
	"database/sql"
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

type Program struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Directory string `json:"directory"`
	Command string `json:"command"`
	Status int `json:"status"`
	Startup int `json:"startup"`
}

type ProgramManager struct {
	db *sql.DB
	mutex sync.Mutex
	running map[string]*exec.Cmd
}

// create a new program manager
func NewProgramManager(db *sql.DB) *ProgramManager {
	return &ProgramManager{
		db: db,
		running: make(map[string]*exec.Cmd),
	}
}

// create a new program to write to the database
func ProgramNew(db *sql.DB, id string, name string, directory string, command string, startup int) error {
	_, err := db.Exec("INSERT INTO programs (id, directory, name, command, status, startup) VALUES (?,?,?,?,?,?);", id, name, directory, command, 0, startup)
	if err != nil {
		return err
	}
	
	return nil
}

// get program(s)
func ProgramGet(db *sql.DB, id string) ([]Program, error) {
	var rows *sql.Rows
	var err error

	if id != "" {
		rows, err = db.Query("SELECT * FROM programs WHERE ID = ?;", id)
	} else {
		rows, err = db.Query("SELECT * FROM programs;")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	programs := make([]Program, 0)
	for rows.Next() {
		var p Program
		if err := rows.Scan(&p.Id, &p.Directory, &p.Command, &p.Status, &p.Startup); err != nil {
			return nil, err
		}

		programs = append(programs, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	
	return programs, nil
}

// update status of program
func ProgramUpdateStatus(db *sql.DB, id string, status int) error {
	_, err := db.Exec("UPDATE programs SET status = ? WHERE id = ?", status, id)
	if err != nil {
		return err
	}

	return nil
}

// start a program
func (manager *ProgramManager) ProgramStart(id string) error {
	programs, err := ProgramGet(manager.db, id)
	if err != nil {
		return err
	} else if len(programs) == 0 {
		return fmt.Errorf("Program %q not found", id)
	}
	program := programs[0]

	parts := strings.Fields(program.Command)
	if len(parts) == 0 {
		return fmt.Errorf("Program %q has an empty command", id)
	}

	manager.mutex.Lock()
	if _, active := manager.running[id]; active {
		manager.mutex.Unlock()
		return fmt.Errorf("Program %q already running", id)
	}

	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Dir = program.Directory
	if err := cmd.Start(); err != nil {
		manager.mutex.Unlock()
		_ = ProgramUpdateStatus(manager.db, id, 0)
		return err
	}
	manager.running[id] = cmd
	manager.mutex.Unlock()

	if err := ProgramUpdateStatus(manager.db, id, 1); err != nil {
		return err
	}

	go func() {
		_ = cmd.Wait()

		manager.mutex.Lock()
		wasTracked := manager.running[id] == cmd
		if wasTracked {
			delete(manager.running, id)
		}
		manager.mutex.Unlock()

		if wasTracked {
			_ = ProgramUpdateStatus(manager.db, id, 0)
		}
	}()

	return nil
}

// stop a program
func (manager *ProgramManager) ProgramStop(id string) error {
	manager.mutex.Lock()
	cmd, active := manager.running[id]
	if active {
		delete(manager.running, id)
	}
	manager.mutex.Unlock()

	if !active {
		_ = ProgramUpdateStatus(manager.db, id, 0)
		return fmt.Errorf("Program %q is not running", id)
	}

	if cmd.Process != nil {
		if err := cmd.Process.Kill(); err != nil {
			_ = ProgramUpdateStatus(manager.db, id, 0)
			return err
		}
	}

	if err := ProgramUpdateStatus(manager.db, id, 0); err != nil {
		return err
	}

	return nil
}