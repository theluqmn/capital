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
	db *sql.DB
	manager *services.ProgramManager
}

// create a new program handler
func ProgramHandlerCreate(db *sql.DB, manager *services.ProgramManager) *ProgramHandler {
	return &ProgramHandler{
		db: db,
		manager: manager,
	}
}

// GET /api/programs
// get program(s) from the database
func (h *ProgramHandler) ProgramList(c *echo.Context) error {
	log.Printf("[%s] GET /api/programs", c.RealIP())

	programs, err := services.ProgramGet(h.db, "")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, programs)
}

// POST /api/programs
// create a new program
func (h *ProgramHandler) ProgramCreate(c *echo.Context) error {
	log.Printf("[%s] POST /api/programs", c.RealIP())

	var request struct {
		Id string `json:"id" form:"id"`
		Name string `json:"name" form:"name"`
		Directory string `json:"directory" form:"directory"`
		Command string `json:"command" form:"command"`
		Startup int `json:"startup" form:"startup"`
	}

	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	if err := services.ProgramNew(h.db, request.Id, request.Name, request.Directory, request.Command, request.Startup); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, map[string]string{"status": "created", "id": request.Id})
}

// POST /api/programs/:id/start
// run a program
func (h *ProgramHandler) ProgramStart(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] POST /api/programs/%s/start", c.RealIP(), id)

	if err := h.manager.ProgramStart(id); err != nil {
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
