package main

import (
	"context"
	"fmt"
	"net/http"

	"main/services"

	"github.com/labstack/echo/v5"
)

func main() {
	fmt.Println("gello world!")

	e := echo.New()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()

	e.Any("/ping", func(c *echo.Context) error {
		return c.String(http.StatusOK, "pong!")
	})

	sc := echo.StartConfig{
		HideBanner: true,
		HidePort: true,
		Address: ":0064",
	}

	if err := sc.Start(context.Background(), e); err != nil {
		fmt.Printf("An error occured: %v", err)
	}
}