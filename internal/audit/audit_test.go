package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	logger := New()
	if logger == nil {
		t.Fatal("New() returned nil")
	}
	if logger.WarningCount() != 0 {
		t.Errorf("expected 0 warnings, got %d", logger.WarningCount())
	}
}

func TestAddWarning(t *testing.T) {
	logger := New()

	logger.AddWarning("error", "test error", 1)
	if logger.WarningCount() != 1 {
		t.Errorf("expected 1 warning, got %d", logger.WarningCount())
	}

	logger.AddWarning("warning", "test warning", 2)
	logger.AddWarning("info", "test info", 3)

	if logger.WarningCount() != 3 {
		t.Errorf("expected 3 warnings, got %d", logger.WarningCount())
	}
}

func TestGetWarnings(t *testing.T) {
	logger := New()

	logger.AddWarning("error", "error msg", 1)
	logger.AddWarning("warning", "warning msg", 2)

	warnings := logger.GetWarnings()
	if len(warnings) != 2 {
		t.Fatalf("expected 2 warnings, got %d", len(warnings))
	}

	if warnings[0].Severity != "error" || warnings[0].Message != "error msg" || warnings[0].WidgetID != 1 {
		t.Errorf("first warning incorrect: %+v", warnings[0])
	}

	if warnings[1].Severity != "warning" || warnings[1].Message != "warning msg" || warnings[1].WidgetID != 2 {
		t.Errorf("second warning incorrect: %+v", warnings[1])
	}
}

func TestGenerateHTMLReport(t *testing.T) {
	logger := New()
	logger.AddWarning("error", "anomalous function detected", 1)
	logger.AddWarning("warning", "unmapped metric", 2)
	logger.AddWarning("unsupported", "watchdog not supported", 3)

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "report.html")

	if err := logger.GenerateHTMLReport(path); err != nil {
		t.Fatalf("GenerateHTMLReport() error = %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read report: %v", err)
	}

	html := string(content)

	required := []string{
		"<!DOCTYPE html>",
		"<html>",
		"<head>",
		"<title>Migration Debt Report</title>",
		"<style>",
		"Migration Debt Report",
		"Generated:",
		"Total Issues: 3",
		"<table>",
		"<th>Severity</th>",
		"<th>Widget ID</th>",
		"<th>Message</th>",
		"<th>Suggestion</th>",
		"error",
		"warning",
		"unsupported",
		"anomalous",
		"unmapped metric",
		"watchdog",
		"</table>",
		"</body>",
		"</html>",
	}

	for _, req := range required {
		if !strings.Contains(html, req) {
			t.Errorf("HTML report missing required content: %q", req)
		}
	}
}

func TestGenerateTextReport(t *testing.T) {
	logger := New()
	logger.AddWarning("error", "error message", 1)
	logger.AddWarning("warning", "warning message", 2)

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "report.txt")

	if err := logger.GenerateTextReport(path); err != nil {
		t.Fatalf("GenerateTextReport() error = %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read report: %v", err)
	}

	text := string(content)

	required := []string{
		"Migration Debt Report",
		"=====================",
		"Generated:",
		"Total Issues: 2",
		"[error] Widget 1: error message",
		"[warning] Widget 2: warning message",
		"Suggestion:",
	}

	for _, req := range required {
		if !strings.Contains(text, req) {
			t.Errorf("Text report missing required content: %q", req)
		}
	}
}

func TestGenerateReportEmpty(t *testing.T) {
	logger := New()

	tmpDir := t.TempDir()

	htmlPath := filepath.Join(tmpDir, "empty.html")
	if err := logger.GenerateHTMLReport(htmlPath); err != nil {
		t.Fatalf("GenerateHTMLReport() with no warnings error = %v", err)
	}

	txtPath := filepath.Join(tmpDir, "empty.txt")
	if err := logger.GenerateTextReport(txtPath); err != nil {
		t.Fatalf("GenerateTextReport() with no warnings error = %v", err)
	}

	htmlContent, _ := os.ReadFile(htmlPath)
	if !strings.Contains(string(htmlContent), "Total Issues: 0") {
		t.Error("HTML report should show 0 total issues")
	}

	txtContent, _ := os.ReadFile(txtPath)
	if !strings.Contains(string(txtContent), "Total Issues: 0") {
		t.Error("Text report should show 0 total issues")
	}
}

func TestGetSuggestion(t *testing.T) {
	tests := []struct {
		message  string
		contains string
	}{
		{"anomalous function", "statistical outlier"},
		{"anomaly detected", "statistical outlier"},
		{"watchdog alert", "Grafana alerting"},
		{"forecast growth", "predict_linear"},
		{"predict future", "predict_linear"},
		{"unsupported feature", "manual"},
		{"random message", "Manual intervention"},
	}

	for _, tt := range tests {
		t.Run(tt.message, func(t *testing.T) {
			suggestion := getSuggestion(tt.message)
			if !strings.Contains(suggestion, tt.contains) {
				t.Errorf("getSuggestion(%q) = %q, expected to contain %q", tt.message, suggestion, tt.contains)
			}
		})
	}
}

func TestGenerateReportFilePermissions(t *testing.T) {
	logger := New()
	logger.AddWarning("error", "test", 1)

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "report.html")

	if err := logger.GenerateHTMLReport(path); err != nil {
		t.Fatalf("GenerateHTMLReport() error = %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat report: %v", err)
	}

	if info.Size() == 0 {
		t.Error("report file is empty")
	}
}
