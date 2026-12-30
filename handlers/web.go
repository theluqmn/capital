// handles sending HTML files
package handlers

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v5"
)

type WebHandler struct {}

func WebHandlerCreate() *WebHandler {
	return &WebHandler{}
}

// /overview
func (h *WebHandler) RenderOverview(c *echo.Context) error {
	log.Printf("[%s] GET /overview", c.RealIP())

	return c.Render(http.StatusOK, "overview", map[string]any{})
}

// /programs
func (h *WebHandler) RenderPrograms(c *echo.Context) error {
	log.Printf("[%s] GET /programs", c.RealIP())

	return c.Render(http.StatusOK, "programs", map[string]any{})
}
// /programs/create
func (h *WebHandler) RenderProgramsCreate(c *echo.Context) error {
	log.Printf("[%s] GET /programs/create", c.RealIP())

	return c.Render(http.StatusOK, "programs-create", map[string]any{})
}

// /tasks
func (h *WebHandler) RenderTasks(c *echo.Context) error {
	log.Printf("[%s] GET /tasks", c.RealIP())

	return c.Render(http.StatusOK, "tasks", map[string]any{})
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