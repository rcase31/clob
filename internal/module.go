package internal

import (
	"github.com/rcase31/clob/internal/config"
	"github.com/rcase31/clob/internal/handler"
	"github.com/rcase31/clob/internal/repository"
	"github.com/rcase31/clob/internal/service"
	"go.uber.org/fx"
)

var Module = fx.Module("internal",
	config.Module,
	repository.ModuleInMemory,
	service.Module,
	handler.Module,
)
