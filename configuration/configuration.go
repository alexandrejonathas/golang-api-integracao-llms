package configuration

import (
	"github.com/alexandrejonathas/golang-api-integracao-llms/internal/infrastructure/api"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type Application struct {
	server *echo.Echo
}

func (a *Application) Start() error {
	a.registerControllers()

	if err := a.server.Start(":3000"); err != nil {
		a.server.Logger.Error("failed to start server", "error", err)
		return err
	}

	return nil
}

func (a *Application) registerControllers() {
	api.NewHelloHandler().Register(a.server)
	api.NewExplicaHandler().Register(a.server)
}

func NewApplication() *Application {
	server := echo.New()
	server.Use(middleware.RequestLogger())
	server.Use(middleware.Recover())

	return &Application{
		server: server,
	}
}