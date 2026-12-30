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

// GET /api/tasks/:id
// get a single task by id
func (h *TaskHandler) TaskGet(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] GET /api/tasks/%s", c.RealIP(), id)

	tasks, err := services.TaskGet(h.db, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if len(tasks) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "task not found"})
	}

	return c.JSON(http.StatusOK, tasks[0])
}

// PATCH /api/tasks/:id
// update a task
func (h *TaskHandler) TaskEdit(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] PATCH /api/tasks/%s", c.RealIP(), id)

	var request struct {
		Name      string `json:"name" form:"name"`
		Directory string `json:"directory" form:"directory"`
		Commands  string `json:"commands" form:"commands"`
		Startup   int    `json:"startup" form:"startup"`
	}

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := services.TaskEdit(h.db, id, request.Name, request.Directory, request.Commands, request.Startup); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "updated", "id": id})
}

// DELETE /api/tasks/:id
// delete a task
func (h *TaskHandler) TaskDelete(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] DELETE /api/tasks/%s", c.RealIP(), id)

	h.manager.TaskStop(id)
	if err := services.TaskDelete(h.db, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "deleted", "id": id})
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