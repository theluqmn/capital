// handles sending HTML files
package handlers

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v5"
)

type WebHandler struct {}

func WebHandlerNew() *WebHandler {
	return &WebHandler{}
}

func (h *WebHandler) RenderOverview(c *echo.Context) error {
	log.Printf("[%s] GET /overview", c.RealIP())

	return c.Render(http.StatusOK, "overview", map[string]any{})
}