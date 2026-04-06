package porter

import (
	"os"
	"testing"
)

func TestMigratorMigrate(t *testing.T) {
	input, err := os.ReadFile("../../testdata/sample_dashboard.json")
	if err != nil {
		t.Fatalf("failed to read test file: %v", err)
	}

	m := NewMigrator(MigratorConfig{})
	output, err := m.Migrate(input)
	if err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	if len(output) == 0 {
		t.Error("expected non-empty output")
	}

	warnings := m.GetAuditLogger().WarningCount()
	if warnings < 1 {
		t.Errorf("expected at least 1 warning for unsupported functions, got %d", warnings)
	}
}

func TestMigratorGetSchemaVersion(t *testing.T) {
	input, err := os.ReadFile("../../testdata/sample_dashboard.json")
	if err != nil {
		t.Fatalf("failed to read test file: %v", err)
	}

	m := NewMigrator(MigratorConfig{})
	_, err = m.Migrate(input)
	if err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	version := m.GetSchemaVersion()
	if version != "2" {
		t.Errorf("expected schema version '2', got %q", version)
	}
}

func TestMigratorInvalidInput(t *testing.T) {
	m := NewMigrator(MigratorConfig{})

	_, err := m.Migrate([]byte("not json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}

	_, err = m.Migrate([]byte(`{"title": "missing widgets"}`))
	if err == nil {
		t.Error("expected error for missing widgets")
	}
}
