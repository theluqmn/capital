package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
)

func main() {
	fmt.Println("gello world!")

	e := echo.New()
	e.IPExtractor = echo.ExtractIPFromRealIPHeader()
	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "gello world from the echo server!")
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