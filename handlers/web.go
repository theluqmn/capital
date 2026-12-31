// handles sending HTML files
package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"time"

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

// /login
func (h *WebHandler) RenderLogin(c *echo.Context, errorMsg string) error {
	log.Printf("[%s] GET /login", c.RealIP())

	return c.Render(http.StatusOK, "login", map[string]any{
		"Error": errorMsg,
	})
}

// /overview
func (h *WebHandler) RenderOverview(c *echo.Context) error {
	log.Printf("[%s] GET /overview", c.RealIP())

	programs, err := services.ProgramGet(h.db, "")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	tasks, err := services.TaskGet(h.db, "")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	cpuInfo, logicalCores, physicalCores := services.ResourceInfoCPU()
	snapshot, err := services.ResourceSample(150 * time.Millisecond)
	if err != nil {
		snapshot = services.ResourceSnapshot{}
	}

	var cpuModel string
	if len(cpuInfo) > 0 {
		cpuModel = cpuInfo[0].ModelName
	}

	return c.Render(http.StatusOK, "overview", map[string]any{
		"Programs":      programs,
		"Tasks":         tasks,
		"CPUModel":      cpuModel,
		"LogicalCores":  logicalCores,
		"PhysicalCores": physicalCores,
		"Snapshot":      snapshot,
	})
}

// /settings
func (h *WebHandler) RenderSettings(c *echo.Context) error {
	log.Printf("[%s] GET /settings", c.RealIP())
	return c.Render(http.StatusOK, "settings", map[string]any{})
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
// /programs/:id/edit
func (h *WebHandler) RenderProgramsEdit(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] GET /programs/%s/edit", c.RealIP(), id)

	programs, err := services.ProgramGet(h.db, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if len(programs) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "program not found"})
	}

	tasks, err := services.TaskGet(h.db, "")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.Render(http.StatusOK, "programs-edit", map[string]any{
		"Program": programs[0],
		"Tasks":   tasks,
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
// /tasks/:id/edit
func (h *WebHandler) RenderTasksEdit(c *echo.Context) error {
	id := c.Param("id")
	log.Printf("[%s] GET /tasks/%s/edit", c.RealIP(), id)

	tasks, err := services.TaskGet(h.db, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	if len(tasks) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "task not found"})
	}

	return c.Render(http.StatusOK, "tasks-edit", map[string]any{
		"Task": tasks[0],
	})
}
