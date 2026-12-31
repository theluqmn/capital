// handlers system resources endpoints and websocket
package handlers

import (
	"log"
	"net/http"
	"time"

	"main/services"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v5"
)

type ResourceHandler struct {
	upgrader websocket.Upgrader
}

// create a new resource handler
func ResourceHandlerCreate() *ResourceHandler {
	return &ResourceHandler{
		upgrader: websocket.Upgrader{
			ReadBufferSize: 1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

// GET /api/resources/info
func (h *ResourceHandler) ResourceInfo(c *echo.Context) error {
	log.Printf("[%s] /api/resources/info", c.RealIP())

	stat, logicalCores, physicalCores := services.ResourceInfoCPU()
	snap, err := services.ResourceSample(200 * time.Millisecond)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]any{
		"cpu_info": stat,
		"logical_cores": logicalCores,
		"physical_cores": physicalCores,
		"snapshot": snap,
	})
}

// GET /api/resources/processes
func (h *ResourceHandler) ResourceProcesses(c *echo.Context) error {
	log.Printf("[%s] GET /api/resources/processes", c.RealIP())

	procs, err := services.ResourceProcessList()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]any{
		"processes": procs,
	})
}

// GET /api/resources/ws
func (h *ResourceHandler) ResouceStreamWS(c *echo.Context) error {
	log.Printf("[%s] WS /api/resources/ws", c.RealIP())

	conn, err := h.upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	ctx := c.Request().Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-done:
			return nil
		case <-ticker.C:
			snap, err := services.ResourceSample(250 * time.Millisecond)
			if err != nil {
				_ = conn.WriteJSON(map[string]string{"error": err.Error()})
				continue
			}

			_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
			if err := conn.WriteJSON(snap); err != nil {
				return nil
			}
		}
	}
}