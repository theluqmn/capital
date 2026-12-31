// functions for task management
// tasks(id TEXT, name TEXT, directory TEXT, commands TEXT, startup INT, status INT)
// commands: input from textarea, parsed into command lines to execute
// startup: 0 = doesnt run on startup, 1 = runs on startup
// status: -1 = error, 0 = not running, 1 = running
package services

import (
	"context"
	"database/sql"
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

type Task struct {
	Id string `json:"id"`
	Name string `json:"name"`
	Directory string `json:"directory"`
	Commands string `json:"commands"`
	Startup int `json:"startup"`
	Status int `json:"status"`
}

type TaskManager struct {
	db      *sql.DB
	mutex   sync.Mutex
	running map[string]context.CancelFunc
}

// create a new task manager
func TaskManagerCreate(db *sql.DB) *TaskManager {
	return &TaskManager{
		db:      db,
		running: make(map[string]context.CancelFunc),
	}
}

// create a new task
func TaskCreate(db *sql.DB, id string, name string, directory string, commands string, startup int) error {
	if _, err := db.Exec(
		"INSERT INTO tasks (id, name, directory, commands, startup, status) VALUES (?,?,?,?,?,0);",
		id, name, directory, commands, startup,
	); err != nil {
		return err
	}
	
	return nil
}

// edit an existing task
func TaskEdit(db *sql.DB, id string, name string, directory string, commands string, startup int) error {
	if _, err := db.Exec(
		"UPDATE tasks SET name = ?, directory = ?, commands = ?, startup = ? WHERE id = ?;",
		name, directory, commands, startup, id,
	); err != nil {
		return err
	}

	return nil
}

// delete a task
func TaskDelete(db *sql.DB, id string) error {
	if _, err := db.Exec(
		"DELETE FROM tasks WHERE id = ?;",
		id,
	); err != nil {
		return err
	}

	return nil
}

// get task(s)
func TaskGet(db *sql.DB, id string) ([]Task, error) {
	var rows *sql.Rows
	var err error

	if id != "" {
		rows, err = db.Query("SELECT * FROM tasks WHERE id = ?;", id)
	} else {
		rows, err = db.Query("SELECT * FROM tasks;")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]Task, 0)
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.Id, &t.Name, &t.Directory, &t.Commands, &t.Startup, &t.Status); err != nil {
			return nil, err
		}

		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// update status of a task
func TaskUpdateStatus(db *sql.DB, id string, status int) error {
	if _, err := db.Exec(
		"UPDATE tasks SET status = ? WHERE id = ?;",
		status, id,
	); err != nil {
		return err
	}

	return nil
}

// parse command inputs into a list to run sequentially
func parseCommandLines(raw string) []string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

// run commands sequentially
func (manager *TaskManager) TaskRun(id string) error {
	tasks, err := TaskGet(manager.db, id)
	if err != nil {
		return err
	} else if len(tasks) == 0 {
		return fmt.Errorf("Task %q not found!", id)
	}
	task := tasks[0]

	lines := parseCommandLines(task.Commands)
	if len(lines) == 0 {
		return fmt.Errorf("Task %q has no commands to run", id)
	}

	manager.mutex.Lock()
	if _, active := manager.running[id]; active {
		manager.mutex.Unlock()
		return fmt.Errorf("Task %q is already running", id)
	}

	ctx, cancel := context.WithCancel(context.Background())
	manager.running[id] = cancel
	manager.mutex.Unlock()

	if err := TaskUpdateStatus(manager.db, id, 1); err != nil {
		cancel()
		manager.mutex.Lock()
		delete(manager.running, id)
		manager.mutex.Unlock()
		return err
	}

	go func() {
		defer cancel()

		finalStatus := 0
		stoppedByUser := false

		for _, line := range lines {
			if ctx.Err() != nil {
				stoppedByUser = true
				break
			}

			parts := strings.Fields(line)
			if len(parts) == 0 {
				continue
			}

			cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)
			if task.Directory != "" {
				cmd.Dir = task.Directory
			}

			if err := cmd.Run(); err != nil {
				if ctx.Err() != nil {
					stoppedByUser = true
				} else {
					finalStatus = -1
				}
				break
			}
		}

		manager.mutex.Lock()
		delete(manager.running, id)
		manager.mutex.Unlock()

		if stoppedByUser {
			finalStatus = 0
		}
		_ = TaskUpdateStatus(manager.db, id, finalStatus)
	}()

	return nil
}

// stop a running task
func (manager *TaskManager) TaskStop(id string) error {
	manager.mutex.Lock()
	cancel, active := manager.running[id]
	if active {
		delete(manager.running, id)
	}
	manager.mutex.Unlock()

	if !active {
		_ = TaskUpdateStatus(manager.db, id, 0)
		return fmt.Errorf("Task %q is not running", id)
	}

	cancel()
	_ = TaskUpdateStatus(manager.db, id, 0)
	return nil
}
