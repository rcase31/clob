package repository

import "go.uber.org/fx"

var ModuleInMemory = fx.Module("repository",
	fx.Provide(
		fx.Annotate(NewMemoryAccountRepository, fx.As(new(AccountRepository))),
		fx.Annotate(NewMemoryOrderRepository, fx.As(new(OrderRepository))),
	),
)
var ModulePostgres = fx.Module("repository", fx.Provide(NewPostgresOrderRepository))
