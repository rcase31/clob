package main

import (
	"github.com/rcase31/clob/internal"
	"go.uber.org/fx"
)

func main() {
	fx.New(internal.Module).Run()
}
