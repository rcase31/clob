package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/fx"

	"github.com/rcase31/clob/internal/config"
	"github.com/rcase31/clob/internal/domain"
	"github.com/rcase31/clob/internal/service"
)

// RegisterRoutes registers HTTP handlers. OrderService is provided via Fx.
func RegisterRoutes(e *echo.Echo, svc *service.OrderService) {
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.GET("/pairs", func(c echo.Context) error {
		syms := domain.ValidCurrencySymbols
		out := make([]string, 0, len(syms)*(len(syms)-1))
		for _, b := range syms {
			for _, q := range syms {
				if b == q {
					continue
				}
				out = append(out, string(b)+"/"+string(q))
			}
		}
		return c.JSON(http.StatusOK, out)
	})

	type createOrderReq struct {
		Type      domain.OrderType      `json:"type"`
		Quantity  int64                 `json:"quantity"`
		AccountID string                `json:"account_id"`
		Currency  domain.CurrencySymbol `json:"currency"`
	}

	e.POST("/orders", func(c echo.Context) error {
		var req createOrderReq
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		o := domain.Order{
			Type:     req.Type,
			Quantity: req.Quantity,
			AcountID: req.AccountID,
			Currency: req.Currency,
		}
		created, err := svc.RegisterOrder(context.Background(), o)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]string{"id": created.ID})
	})

	e.GET("/orders/:id", func(c echo.Context) error {
		id := c.Param("id")
		ord, err := svc.GetOrder(context.Background(), id)
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
		}
		return c.JSON(http.StatusOK, ord)
	})

	e.POST("/orders/:id/cancel", func(c echo.Context) error {
		id := c.Param("id")
		ord, err := svc.CancelOrder(context.Background(), id)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, ord)
	})
}

func StartServer(lc fx.Lifecycle, e *echo.Echo, cfg config.Config) {
	srv := &http.Server{
		Addr:    cfg.Port,
		Handler: e,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			e.Logger.Info("starting server")
			go func() {
				_ = srv.ListenAndServe()
			}()
			// small sleep to allow background goroutine to run
			time.Sleep(50 * time.Millisecond)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			return srv.Shutdown(timeoutCtx)
		},
	})
}
