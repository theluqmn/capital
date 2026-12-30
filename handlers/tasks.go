// handles endpoints for tasks
package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"main/services"

	"github.com/labstack/echo/v5"
)

type TaskHandler struct {
	db *sql.DB
	manager *services.TaskManager
}

// create a new program handler
func TaskHandlerCreate(db *sql.DB, manager *services.TaskManager) *TaskHandler {
	return &TaskHandler{
		db: db,
		manager: manager,
	}
}

// GET /api/tasks
// get tasks from the database
func (h *TaskHandler) TaskList(c *echo.Context) error {
	log.Printf("[%s] GET /api/tasks", c.RealIP())

	tasks, err := services.TaskGet(h.db, "")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, tasks)
}

// POST /api/tasks
// create a new task
func (h *TaskHandler) TaskCreate(c *echo.Context) error {
	log.Printf("[%s] POST /api/tasks", c.RealIP())
	
	var request struct {
		Id string `json:"id" form:"id"`
		Name string `json:"name" form:"name"`
		Directory string `json:"directory" form:"directory"`
		Commands string `json:"commands" form:"commands"`
		Startup int `json:"startup" form:"startup"`
	}

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := services.TaskCreate(h.db, request.Id, request.Name, request.Directory, request.Commands, request.Startup); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, map[string]string{"status": "created", "id": request.Id})
}

// POST /api/tasks/:id/run
// run a task
func (h *TaskHandler) TaskRun(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] POST /api/tasks/%s/run", c.RealIP(), id)

	if err := h.manager.TaskRun(id); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"id": id, "status": "running"})
}

// POST /api/tasks/:id/stop
// stop a program
func (h *TaskHandler) TaskStop(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] POST /api/tasks/%s/stop", c.RealIP(), id)

	if err := h.manager.TaskStop(id); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"id": id, "status": "stopped"})
}