package internal

import (
	"testing"

	"go.uber.org/fx"
)

func TestModule(t *testing.T) {
	err := fx.ValidateApp(Module)
	if err != nil {
		t.Fatal(err)

	}
}
