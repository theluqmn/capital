// provides functions for program management
// programs(id TEXT, name TEXT, directory TEXT, task TEXT, command TEXT, startup INT, status INT)
// task: id of the task to run before running the program
// status: 1 = running, 0 = not running
// startup: 1 = starts on startup, 0 = doesnt
package services

import (
	"context"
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
	Task string `json:"task"`
	Command string `json:"command"`
	Startup int `json:"startup"`
	Status int `json:"status"`
}

type runningProgram struct {
	cmd *exec.Cmd
	cancel context.CancelFunc
}

type ProgramManager struct {
	db *sql.DB
	mutex sync.Mutex
	running map[string]runningProgram
}

// create a new program manager
func ProgramManagerCreate(db *sql.DB) *ProgramManager {
	return &ProgramManager{
		db: db,
		running: make(map[string]runningProgram),
	}
}

// create a new program
func ProgramCreate(db *sql.DB, id string, name string, directory string, task string, command string, startup int) error {
	if _, err := db.Exec(
		"INSERT INTO programs (id, name, directory, task, command, startup, status) VALUES (?,?,?,?,?,?,0);",
		id, name, directory, task, command, startup,
	); err != nil {
		return err
	}

	return nil
}

// edit an existing program
func ProgramEdit(db *sql.DB, id string, name string, directory string, task string, command string, startup int) error {
	if _, err := db.Exec(
		"UPDATE programs SET name = ?, directory = ?, task = ?, command = ?, startup = ? WHERE id = ?;",
		name, directory, task, command, startup, id,
	); err != nil {
		return err
	}

	return nil
}

// delete a program
func ProgramDelete(db *sql.DB, id string) error {
	if _, err := db.Exec(
		"DELETE FROM programs WHERE id = ?",
		id,
	); err != nil {
		return err
	}

	return nil
}

// get program(s)
func ProgramGet(db *sql.DB, id string) ([]Program, error) {
	var rows *sql.Rows
	var err error

	if id != "" {
		rows, err = db.Query("SELECT * FROM programs WHERE id = ?;", id)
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
		if err := rows.Scan(&p.Id, &p.Name, &p.Directory, &p.Task, &p.Command, &p.Startup, &p.Status); err != nil {
			return nil, err
		}

		programs = append(programs, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return programs, nil
}

// update status of a program
func ProgramUpdateStatus(db *sql.DB, id string, status int) error {
	_, err := db.Exec("UPDATE programs SET status = ? WHERE id = ?;", status, id)
	if err != nil {
		return err
	}

	return nil
}

// start a program (runs the task specified first if any)
func (manager *ProgramManager) ProgramStart(id string, taskManager *TaskManager) error {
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
		return fmt.Errorf("Program %q is already running", id)
	}
	manager.mutex.Unlock()

	if program.Task != "" && taskManager != nil {
		if err := taskManager.TaskRun(program.Task); err != nil {
			return fmt.Errorf("Failed to start startup task %q: %w", program.Task, err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)
	if program.Directory != "" {
		cmd.Dir = program.Directory
	}

	if err := cmd.Start(); err != nil {
		cancel()
		_ = ProgramUpdateStatus(manager.db, id, 0)
		return err
	}

	manager.mutex.Lock()
	manager.running[id] = runningProgram{cmd: cmd, cancel: cancel}
	manager.mutex.Unlock()

	if err := ProgramUpdateStatus(manager.db, id, 1); err != nil {
		cancel()
		manager.mutex.Lock()
		delete(manager.running, id)
		manager.mutex.Unlock()
		return err
	}

	go func() {
		defer cancel()
		_ = cmd.Wait()

		manager.mutex.Lock()
		entry, wasTracked := manager.running[id]
		if wasTracked && entry.cmd == cmd {
			delete(manager.running, id)
		}
		manager.mutex.Unlock()

		if wasTracked && entry.cmd == cmd {
			_ = ProgramUpdateStatus(manager.db, id, 0)
		}
	}()

	return nil
}

// stop a running program
func (manager *ProgramManager) ProgramStop(id string) error {
	manager.mutex.Lock()
	entry, active := manager.running[id]
	if active {
		delete(manager.running, id)
	}
	manager.mutex.Unlock()

	if !active {
		_ = ProgramUpdateStatus(manager.db, id, 0)
		return fmt.Errorf("Program %q is not running", id)
	}

	entry.cancel()
	if entry.cmd != nil && entry.cmd.Process != nil {
		_ = entry.cmd.Process.Kill()
	}

	_ = ProgramUpdateStatus(manager.db, id, 0)
	return nil
}