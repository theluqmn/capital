// handles sending HTML files
package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"main/services"

	"github.com/labstack/echo/v5"
)

type WebHandler struct {
	db *sql.DB
}

func WebHandlerCreate(db *sql.DB) *WebHandler {
	return &WebHandler{
		db: db,
	}
}

// /overview
func (h *WebHandler) RenderOverview(c *echo.Context) error {
	log.Printf("[%s] GET /overview", c.RealIP())

	return c.Render(http.StatusOK, "overview", map[string]any{})
}

// /programs
func (h *WebHandler) RenderPrograms(c *echo.Context) error {
	log.Printf("[%s] GET /programs", c.RealIP())

	programs, err := services.ProgramGet(h.db, "")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.Render(http.StatusOK, "programs", map[string]any{
		"Programs": programs,
	})
}
// /programs/create
func (h *WebHandler) RenderProgramsCreate(c *echo.Context) error {
	log.Printf("[%s] GET /programs/create", c.RealIP())

	tasks, err := services.TaskGet(h.db, "")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.Render(http.StatusOK, "programs-create", map[string]any{
		"Tasks": tasks,
	})
}

// /tasks
func (h *WebHandler) RenderTasks(c *echo.Context) error {
	log.Printf("[%s] GET /tasks", c.RealIP())

	tasks, err := services.TaskGet(h.db, "")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.Render(http.StatusOK, "tasks", map[string]any{
		"Tasks": tasks,
	})
}
// /tasks/create
func (h *WebHandler) RenderTasksCreate(c *echo.Context) error {
	log.Printf("[%s] GET /tasks/create", c.RealIP())

	return c.Render(http.StatusOK, "tasks-create", map[string]any{})
}
// /tasks/edit
func (h *WebHandler) RenderTasksEdit(c *echo.Context) error {
	log.Printf("[%s] GET /tasks/:id/edit", c.RealIP())

	return c.Render(http.StatusOK, "tasks-edit", map[string]any{})
}
