package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/rcase31/clob/internal/domain"
	"github.com/rcase31/clob/internal/service"
)

func registerOrderRoutes(e *echo.Echo, orderSvc *service.OrderService) {
	type createOrderReq struct {
		Type      domain.OrderType      `json:"type"`
		Quantity  int64                 `json:"quantity"`
		AccountID string                `json:"account_id"`
		Currency  domain.CurrencySymbol `json:"currency"`
		Price     string                `json:"price"`
		BookID    string                `json:"book_id"`
	}

	e.POST("/orders", func(c echo.Context) error {
		var req createOrderReq
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		input := service.CreateOrderInput{
			Type:      req.Type,
			Quantity:  req.Quantity,
			AccountID: req.AccountID,
			Currency:  req.Currency,
			Price:     req.Price,
			BookID:    req.BookID,
		}

		created, err := orderSvc.CreateOrder(context.Background(), input)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrOrderBookNotFound):
				return c.JSON(http.StatusBadRequest, map[string]string{"error": "book not found"})
			case errors.Is(err, service.ErrOrderInvalidQuantity):
				return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			case errors.Is(err, service.ErrOrderInvalidPrice):
				return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			case errors.Is(err, service.ErrAccountNotFound):
				return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			case errors.Is(err, service.ErrInsufficientFunds):
				return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			case errors.Is(err, service.ErrInvalidReserveAmount):
				return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			default:
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
			}
		}
		return c.JSON(http.StatusOK, map[string]string{"id": created.ID})
	})

	e.GET("/orders/:id", func(c echo.Context) error {
		id := c.Param("id")
		ord, err := orderSvc.GetOrder(context.Background(), id)
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		return c.JSON(http.StatusOK, ord)
	})

	e.POST("/orders/:id/cancel", func(c echo.Context) error {
		id := c.Param("id")
		ord, err := orderSvc.CancelOrder(context.Background(), id)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrOrderNotFound):
				return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
			case errors.Is(err, service.ErrOrderNotPending):
				return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			case errors.Is(err, service.ErrInvalidReleaseAmount):
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
			case errors.Is(err, service.ErrAccountNotFound):
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
			default:
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
			}
		}
		return c.JSON(http.StatusOK, ord)
	})
}
