package main

import (
	"testing"
)

func TestRootCommand(t *testing.T) {
	if rootCmd == nil {
		t.Fatal("rootCmd is nil")
	}

	if rootCmd.Use != "porter" {
		t.Errorf("expected Use 'porter', got %q", rootCmd.Use)
	}

	if rootCmd.Short == "" {
		t.Error("rootCmd Short is empty")
	}

	if rootCmd.Long == "" {
		t.Error("rootCmd Long is empty")
	}
}

func TestMigrateCommand(t *testing.T) {
	if migrateCmd == nil {
		t.Fatal("migrateCmd is nil")
	}

	if migrateCmd.Use != "migrate [input.json]" {
		t.Errorf("expected Use 'migrate [input.json]', got %q", migrateCmd.Use)
	}

	if migrateCmd.Args == nil {
		t.Error("migrateCmd Args is nil")
	}

	if migrateCmd.RunE == nil {
		t.Error("migrateCmd RunE is nil")
	}
}

func TestMigrateCommandFlags(t *testing.T) {
	flags := migrateCmd.Flags()

	if flags == nil {
		t.Fatal("flags is nil")
	}

	tests := []struct {
		name         string
		defaultValue string
	}{
		{"output", "grafana_export.json"},
		{"mapping", ""},
		{"report-dir", "."},
		{"dry-run", "false"},
		{"verbose", "false"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := flags.Lookup(tt.name)
			if f == nil {
				t.Fatalf("flag %q not found", tt.name)
			}
			if f.DefValue != tt.defaultValue {
				t.Errorf("flag %q default = %q, want %q", tt.name, f.DefValue, tt.defaultValue)
			}
		})
	}
}

func TestRootCommandHasMigrateSubcommand(t *testing.T) {
	cmd, _, err := rootCmd.Find([]string{"migrate"})
	if err != nil {
		t.Fatalf("rootCmd.Find() error = %v", err)
	}

	if cmd == nil {
		t.Fatal("migrate subcommand not found")
	}

	if cmd.Use != "migrate [input.json]" {
		t.Errorf("expected Use 'migrate [input.json]', got %q", cmd.Use)
	}
}
