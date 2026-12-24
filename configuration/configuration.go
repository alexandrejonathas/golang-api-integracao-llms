package configuration

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type Application struct {
	Server *echo.Echo
}

func (a *Application) Start() error {
	if err := a.Server.Start(":3000"); err != nil {
		a.Server.Logger.Error("failed to start server", "error", err)
		return err
	}

	return nil
}

func NewApplication() *Application {
	server := echo.New()
	server.Use(middleware.RequestLogger())
	server.Use(middleware.Recover())

	return &Application{
		Server: server,
	}
}