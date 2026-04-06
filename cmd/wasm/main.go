//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/observability-porter/porter/pkg/porter"
)

func main() {
	c := make(chan struct{}, 0)

	js.Global().Set("migrateDashboard", js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) < 1 {
			return map[string]any{
				"error": "missing input argument",
			}
		}

		input := args[0].String()
		m := porter.NewMigrator(porter.MigratorConfig{})
		output, err := m.Migrate([]byte(input))

		if err != nil {
			return map[string]any{
				"error": err.Error(),
			}
		}

		return map[string]any{
			"output": string(output),
		}
	}))

	<-c
}
