package main

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"

	"main/handlers"
	"main/services"

	"github.com/labstack/echo/v5"
)

//go:embed web
var webFiles embed.FS

type Template struct { templates *template.Template }

func (t *Template) Render(c *echo.Context, w io.Writer, name string, data any) error {
	return t.templates.ExecuteTemplate(w, name, data)
}

// register routes into echo
func registerRoutes(e *echo.Echo) {
	// handlers
	webHandler := handlers.WebHandlerNew()

	// redirects
	// theres 2 because apparently go echo treats '/' and '' as 2 different URLs lol so this is mandatory. sorry.
	e.GET("/", func(c *echo.Context) error {
		return c.Redirect(http.StatusPermanentRedirect, "/overview")
	})

	e.GET("", func(c *echo.Context) error {
		return c.Redirect(http.StatusPermanentRedirect, "/overview")
	})
	
	// public routes
	e.Any("/ping", func(c *echo.Context) error {
		return c.String(http.StatusOK, "pong!")
	})
	
	e.Static("/static", "public")

	// render HTML
	e.GET("/overview", webHandler.RenderOverview)
	e.GET("/programs", webHandler.RenderPrograms)
}

// Capital's main function
func main() {
	fmt.Println("gello world!")

	renderer := &Template{ templates: template.Must(template.ParseFS(os.DirFS("web"), "*.html", "*/*.html"))}

	// init database
	db, err := services.DatabaseNew("./data/database.sqlite")
	if err != nil {
		log.Fatalf("Failed to initialise database: %v", err)
	}
	defer db.Close()

	// init echo
	e := echo.New()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()
	e.Renderer = renderer
	echoConfig := echo.StartConfig{
		HideBanner: true,
		HidePort: true,
		Address: ":0064",
	}
	registerRoutes(e)

	services.ResourceMonitor(db)

	// start/run the server
	if err := echoConfig.Start(context.Background(), e); err != nil {
		fmt.Printf("Unexpected shut down: %v", err)
	}
}