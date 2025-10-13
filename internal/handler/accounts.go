package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/anz-bank/decimal/d64"
	"github.com/labstack/echo/v4"

	"github.com/rcase31/clob/internal/domain"
	"github.com/rcase31/clob/internal/service"
)

func registerAccountRoutes(e *echo.Echo, accountSvc *service.AccountService) {
	type createAccountReq struct {
		UserID           string                `json:"user_id"`
		Currency         domain.CurrencySymbol `json:"currency"`
		AvailableBalance string                `json:"available_balance"`
		LockedBalance    string                `json:"locked_balance"`
	}

	parseDecimal := func(raw string) (d64.Decimal, error) {
		if strings.TrimSpace(raw) == "" {
			return d64.Zero, nil
		}
		return d64.Parse(raw)
	}

	e.POST("/accounts", func(c echo.Context) error {
		var req createAccountReq
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		available, err := parseDecimal(req.AvailableBalance)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid available_balance"})
		}
		locked, err := parseDecimal(req.LockedBalance)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid locked_balance"})
		}

		acc, err := accountSvc.CreateAccount(context.Background(), domain.Account{
			UserID:           req.UserID,
			Currency:         req.Currency,
			AvailableBalance: available,
			LockedBalance:    locked,
		})
		if err != nil {
			switch {
			case errors.Is(err, service.ErrInvalidAccount):
				return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
			case errors.Is(err, service.ErrAccountAlreadyExists):
				return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
			default:
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
			}
		}
		return c.JSON(http.StatusOK, map[string]string{"id": acc.ID})
	})

	e.GET("/accounts/:id", func(c echo.Context) error {
		acc, err := accountSvc.GetAccount(context.Background(), c.Param("id"))
		if err != nil {
			if errors.Is(err, service.ErrAccountNotFound) {
				return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
			}
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, acc)
	})
}
