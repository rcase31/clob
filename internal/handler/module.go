package handler

import (
	"github.com/labstack/echo/v4"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"http handler",
	// provide Echo plus an in-memory repository and the OrderService
	fx.Provide(
		NewEcho,
	),
	fx.Invoke(
		RegisterRoutes,
		StartServer,
	),
)

func NewEcho() *echo.Echo {
	e := echo.New()
	return e
}
