package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/rcase31/clob/internal/service"
)

// RegisterRoutes wires HTTP endpoints for the application.
func RegisterRoutes(e *echo.Echo, orderSvc *service.OrderService, accountSvc *service.AccountService) {
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	registerBookRoutes(e)
	registerAccountRoutes(e, accountSvc)
	registerOrderRoutes(e, orderSvc)
}
