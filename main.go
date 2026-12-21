package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"main/services"

	"github.com/labstack/echo/v5"
)

func main() {
	fmt.Println("gello world!")

	db, err := services.DatabaseNew("./data/database.sqlite")
	if err != nil {
		log.Fatalf("Failed to initialise database: %v", err)
	}
	defer db.Close()

	e := echo.New()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()
	echoConfig := echo.StartConfig{
		HideBanner: true,
		HidePort: true,
		Address: ":0064",
	}

	e.Any("/ping", func(c *echo.Context) error {
		return c.String(http.StatusOK, "pong!")
	})

	services.ResourceMonitor(db)

	if err := echoConfig.Start(context.Background(), e); err != nil {
		fmt.Printf("Unexpected shut down: %v", err)
	}
}