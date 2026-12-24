package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

type HelloHandler struct {}

func NewHelloHandler() *HelloHandler {
	return &HelloHandler{}
}

func (hs *HelloHandler) Register(server *echo.Echo) {
	server.GET("/", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message":"Hello, World!"})
	})
}