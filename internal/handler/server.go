package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/fx"

	"github.com/rcase31/clob/internal/config"
)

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
