package main

import (
	"net/http"

	"github.com/alexandrejonathas/golang-api-integracao-llms/configuration"
	"github.com/labstack/echo/v5"
)

func main() {
	app := configuration.NewApplication()

	app.Server.GET("/", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message":"Hello, World!"})
	})

	app.Start()
}