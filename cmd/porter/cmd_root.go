package main

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "porter",
	Short: "The Observability Porter - Datadog to Grafana deterministic transpiler",
	Long: `The Observability Porter is a high-performance, deterministic compiler
designed to automate the migration of monitoring dashboards from Datadog to Grafana.

By utilizing a "No-AI" approach, it ensures 100% data privacy and predictable,
bit-perfect logic translation.`,
}

func init() {
	rootCmd.AddCommand(migrateCmd)
}
