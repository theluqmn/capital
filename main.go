package main

import (
	"context"
	"database/sql"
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
	"github.com/labstack/echo/v5/middleware"
)

//go:embed public
var webFiles embed.FS

type Template struct { templates *template.Template }

// render the HTML templates
func (t *Template) Render(c *echo.Context, w io.Writer, name string, data any) error {
	return t.templates.ExecuteTemplate(w, name, data)
}

// register routes into echo
func registerRoutes(e *echo.Echo, db *sql.DB, programManager *services.ProgramManager, taskManager *services.TaskManager) {
	webHandler := handlers.WebHandlerCreate(db)
	taskHandler := handlers.TaskHandlerCreate(db, taskManager)
	programHandler := handlers.ProgramHandlerCreate(db, programManager, taskManager)
	resourceHandler := handlers.ResourceHandlerCreate()
	authenticationHandler := handlers.AuthenticationHandlerCreate(db, webHandler, os.Getenv("COOKIE_SECURE") == "true")

	// redirects
	e.GET("/capital", func(c *echo.Context) error {
		return c.Redirect(http.StatusPermanentRedirect, "/capital/overview")
	})

	// public routes
	e.GET("/capital/login", authenticationHandler.LoginGet)
	e.POST("/capital/login", authenticationHandler.Login)
	e.POST("/capital/logout", authenticationHandler.Logout)

	e.Any("/capital/ping", func(c *echo.Context) error {
		return c.String(http.StatusOK, "pong!")
	})

	e.Static("/capital/assets", "public/assets")
	e.Static("/capital/js", "public/js")

	// protected HTML routes
	dash := e.Group("/capital", authenticationHandler.RequireAuthentication)
	dash.GET("/overview", webHandler.RenderOverview)
	dash.GET("/settings", webHandler.RenderSettings)

	dash.GET("/programs", webHandler.RenderPrograms)
	dash.GET("/programs/create", webHandler.RenderProgramsCreate)
	dash.GET("/programs/:id/edit", webHandler.RenderProgramsEdit)

	dash.GET("/tasks", webHandler.RenderTasks)
	dash.GET("/tasks/create", webHandler.RenderTasksCreate)
	dash.GET("/tasks/:id/edit", webHandler.RenderTasksEdit)

	// protected API routes
	api := e.Group("/capital/api", authenticationHandler.RequireAuthentication)

	api.GET("/programs", programHandler.ProgramList)
	api.GET("/programs/:id", programHandler.ProgramGet)
	api.POST("/programs", programHandler.ProgramCreate)
	api.PATCH("/programs/:id", programHandler.ProgramEdit)
	api.DELETE("/programs/:id", programHandler.ProgramDelete)
	api.POST("/programs/:id/start", programHandler.ProgramStart)
	api.POST("/programs/:id/stop", programHandler.ProgramStop)

	api.GET("/tasks", taskHandler.TaskList)
	api.POST("/tasks", taskHandler.TaskCreate)
	api.GET("/tasks/:id", taskHandler.TaskGet)
	api.PATCH("/tasks/:id", taskHandler.TaskEdit)
	api.DELETE("/tasks/:id", taskHandler.TaskDelete)
	api.POST("/tasks/:id/run", taskHandler.TaskRun)
	api.POST("/tasks/:id/stop", taskHandler.TaskStop)

	api.GET("/resources/info", resourceHandler.ResourceInfo)
	api.GET("/resources/processes", resourceHandler.ResourceProcesses)
	api.GET("/resources/ws", resourceHandler.ResouceStreamWS)
}

// start startup programs and tasks
func startOnStartup(db *sql.DB, programManager *services.ProgramManager, taskManager *services.TaskManager) error {
	// purge leftover running status from a previous process
	if _, err := db.Exec("UPDATE programs SET status = 0;"); err != nil {
		return fmt.Errorf("failed to reset program statuses: %w", err)
	}

	if _, err := db.Exec("UPDATE tasks SET status = 0;"); err != nil {
		return fmt.Errorf("failed to reset task statuses: %w", err)
	}

	tasks, err := services.TaskGet(db, "")
	if err != nil {
		return fmt.Errorf("failed to load tasks for startup: %w", err)
	}

	programs, err := services.ProgramGet(db, "")
	if err != nil {
		return fmt.Errorf("failed to load programs for startup: %w", err)
	}

	// start the tasks and programs
	go func() {
		for _, t := range tasks {
			if t.Startup == 1 && taskManager != nil {
				log.Printf("Startup: running task %q (%s)", t.Name, t.Id)
				if err := taskManager.TaskRun(t.Id); err != nil {
					log.Printf("Startup: failed to start task %q: %v", t.Id, err)
				}
			}
		}

		for _, p := range programs {
			if p.Startup == 1 && programManager != nil {
				log.Printf("Startup: program %q (%s)", p.Name, p.Id)
				if err := programManager.ProgramStart(p.Id, taskManager); err != nil {
					log.Printf("Startup: failed to start program %q: %v", p.Id, err)
				}
			}
		}
	}()

	return nil
}

// capital's main function
func main() {
	fmt.Println("gello world!")

	cliOpts, err := services.ParseCLI(os.Args[1:], os.Stderr)
	if err != nil {
		os.Exit(2)
	}

	// init database
	db, err := services.DatabaseCreate(cliOpts.DBPath)
	if err != nil {
		log.Fatalf("Failed to initialise database: %v", err)
	}
	defer db.Close()

	if handled, code := services.RunCLI(db, cliOpts, os.Stdout, os.Stderr); handled {
		_ = db.Close()
		os.Exit(code)
	}

	// init other stuff
	renderer := &Template{templates: template.Must(template.ParseFS(os.DirFS("public"), "html/*.html", "html/*/*.html"))}
	programManager := services.ProgramManagerCreate(db)
	taskManager := services.TaskManagerCreate(db)
	services.ResourceMonitor(db)
	services.SessionCleanupExpired(db)

	// init echo
	e := echo.New()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()
	e.Renderer = renderer
	e.Pre(middleware.RemoveTrailingSlash())
	echoConfig := echo.StartConfig{
		HideBanner: true,
		HidePort:   true,
		Address:    ":0064",
	}
	registerRoutes(e, db, programManager, taskManager)
	if err := startOnStartup(db, programManager, taskManager); err != nil {
		log.Printf("Startup warning: %v", err)
	}

	// start/run the server
	if err := echoConfig.Start(context.Background(), e); err != nil {
		fmt.Printf("Unexpected shut down: %v", err)
	}
}