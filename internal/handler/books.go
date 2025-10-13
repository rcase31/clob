package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/rcase31/clob/internal/domain"
)

func registerBookRoutes(e *echo.Echo) {
	e.GET("/books", func(c echo.Context) error {
		return c.JSON(http.StatusOK, domain.ListBooks())
	})
}
