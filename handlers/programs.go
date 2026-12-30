// handles endpoints for the programs
package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"main/services"

	"github.com/labstack/echo/v5"
)

type ProgramHandler struct {
	db          *sql.DB
	manager     *services.ProgramManager
	taskManager *services.TaskManager
}

// create a new program handler
func ProgramHandlerCreate(db *sql.DB, manager *services.ProgramManager, taskManager *services.TaskManager) *ProgramHandler {
	return &ProgramHandler{
		db:          db,
		manager:     manager,
		taskManager: taskManager,
	}
}

// GET /api/programs
// get all programs from the database
func (h *ProgramHandler) ProgramList(c *echo.Context) error {
	log.Printf("[%s] GET /api/programs", c.RealIP())

	programs, err := services.ProgramGet(h.db, "")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, programs)
}

// GET /api/programs/:id
// get a single program by id
func (h *ProgramHandler) ProgramGet(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] GET /api/programs/%s", c.RealIP(), id)

	programs, err := services.ProgramGet(h.db, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if len(programs) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "program not found"})
	}

	return c.JSON(http.StatusOK, programs[0])
}

// POST /api/programs
// create a new program
func (h *ProgramHandler) ProgramCreate(c *echo.Context) error {
	log.Printf("[%s] POST /api/programs", c.RealIP())

	var request struct {
		Id        string `json:"id" form:"id"`
		Name      string `json:"name" form:"name"`
		Directory string `json:"directory" form:"directory"`
		Task      string `json:"task" form:"task"`
		Command   string `json:"command" form:"command"`
		Startup   int    `json:"startup" form:"startup"`
	}

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := services.ProgramCreate(h.db, request.Id, request.Name, request.Directory, request.Task, request.Command, request.Startup); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, map[string]string{"status": "created", "id": request.Id})
}

// PATCH /api/programs/:id
// update an existing program
func (h *ProgramHandler) ProgramEdit(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] PATCH /api/programs/%s", c.RealIP(), id)

	var request struct {
		Name      string `json:"name" form:"name"`
		Directory string `json:"directory" form:"directory"`
		Task      string `json:"task" form:"task"`
		Command   string `json:"command" form:"command"`
		Startup   int    `json:"startup" form:"startup"`
	}

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := services.ProgramEdit(h.db, id, request.Name, request.Directory, request.Task, request.Command, request.Startup); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "updated", "id": id})
}

// DELETE /api/programs/:id
// delete a program
func (h *ProgramHandler) ProgramDelete(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] DELETE /api/programs/%s", c.RealIP(), id)

	_ = h.manager.ProgramStop(id)
	if err := services.ProgramDelete(h.db, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// POST /api/programs/:id/start
// run a program
func (h *ProgramHandler) ProgramStart(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] POST /api/programs/%s/start", c.RealIP(), id)

	if err := h.manager.ProgramStart(id, h.taskManager); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"id": id, "status": "running"})
}

// POST /api/programs/:id/stop
// stop a program
func (h *ProgramHandler) ProgramStop(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] POST /api/programs/%s/stop", c.RealIP(), id)

	if err := h.manager.ProgramStop(id); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"id": id, "status": "stopped"})
}
