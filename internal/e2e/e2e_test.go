package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/observability-porter/porter/internal/audit"
	"github.com/observability-porter/porter/internal/parser"
	"github.com/observability-porter/porter/internal/serializer"
	"github.com/observability-porter/porter/internal/transform"
	"gopkg.in/yaml.v3"
)

func testdataPath(filename string) string {
	_, b, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(b), "../..")
	return filepath.Join(root, "testdata", filename)
}

func rootPath(filename string) string {
	_, b, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(b), "../..")
	return filepath.Join(root, filename)
}

func loadDefaultMapping(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile(rootPath("mapping.yaml"))
	if err != nil {
		t.Fatalf("failed to read mapping.yaml: %v", err)
	}

	var cfg struct {
		Mapping map[string]string `yaml:"mapping"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("failed to parse mapping.yaml: %v", err)
	}

	return cfg.Mapping
}

type GrafanaOutput struct {
	SchemaVersion int                    `json:"schemaVersion"`
	Title         string                 `json:"title"`
	UID           string                 `json:"uid"`
	Time          map[string]string      `json:"time"`
	Panels        []GrafanaPanel         `json:"panels"`
	Refresh       string                 `json:"refresh"`
	Timezone      string                 `json:"timezone"`
	Templating    map[string]interface{} `json:"templating"`
	Annotations   map[string]interface{} `json:"annotations"`
	Editable      bool                   `json:"editable"`
	Style         string                 `json:"style"`
	Tags          []string               `json:"tags"`
}

type GrafanaPanel struct {
	ID          int                    `json:"id"`
	Title       string                 `json:"title"`
	Type        string                 `json:"type"`
	GridPos     GrafanaGridPos         `json:"gridPos"`
	Targets     []GrafanaTarget        `json:"targets,omitempty"`
	FieldConfig map[string]interface{} `json:"fieldConfig"`
	Options     map[string]interface{} `json:"options"`
}

type GrafanaGridPos struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

type GrafanaTarget struct {
	Expr         string `json:"expr"`
	RefID        string `json:"refId"`
	LegendFormat string `json:"legendFormat,omitempty"`
	Datasource   GrafanaDatasource `json:"datasource"`
}

type GrafanaDatasource struct {
	Type string `json:"type"`
	UID  string `json:"uid"`
}

func runMigration(t *testing.T, inputPath string, mapping map[string]string) (*GrafanaOutput, *audit.AuditLogger, error) {
	t.Helper()

	input, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, nil, err
	}

	p := parser.New()
	dashboard, err := p.Parse(input)
	if err != nil {
		return nil, nil, err
	}

	builder := parser.NewIRBuilder()
	ir, err := builder.Build(dashboard)
	if err != nil {
		return nil, nil, err
	}

	auditLogger := audit.New()
	transformer := transform.New(mapping, auditLogger)
	if err := transformer.Transform(ir); err != nil {
		return nil, nil, err
	}

	s := serializer.New()
	output, err := s.Serialize(ir)
	if err != nil {
		return nil, nil, err
	}

	var grafana GrafanaOutput
	if err := json.Unmarshal(output, &grafana); err != nil {
		return nil, nil, err
	}

	return &grafana, auditLogger, nil
}

func TestE2E_SimpleDashboard(t *testing.T) {
	grafana, auditLogger, err := runMigration(t, testdataPath("sample_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	if grafana.SchemaVersion != 40 {
		t.Errorf("expected schema version 40, got %d", grafana.SchemaVersion)
	}

	if grafana.Title != "Infrastructure Overview" {
		t.Errorf("expected title 'Infrastructure Overview', got %q", grafana.Title)
	}

	if grafana.UID != "migrated-from-datadog" {
		t.Errorf("expected UID 'migrated-from-datadog', got %q", grafana.UID)
	}

	if !grafana.Editable {
		t.Error("expected dashboard to be editable")
	}

	if grafana.Timezone != "browser" {
		t.Errorf("expected timezone 'browser', got %q", grafana.Timezone)
	}

	if grafana.Refresh != "5s" {
		t.Errorf("expected refresh '5s', got %q", grafana.Refresh)
	}

	if len(grafana.Tags) != 2 || grafana.Tags[0] != "migrated" || grafana.Tags[1] != "datadog" {
		t.Errorf("expected tags ['migrated', 'datadog'], got %v", grafana.Tags)
	}

	if len(grafana.Panels) != 7 {
		t.Errorf("expected 7 panels, got %d", len(grafana.Panels))
	}

	if auditLogger.WarningCount() != 1 {
		t.Errorf("expected 1 warning (anomaly detection), got %d", auditLogger.WarningCount())
	}
}

func TestE2E_ComplexDashboard(t *testing.T) {
	grafana, auditLogger, err := runMigration(t, 	testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	if grafana.Title != "Complex Multi-Service Infrastructure Dashboard" {
		t.Errorf("expected correct title, got %q", grafana.Title)
	}

	if len(grafana.Panels) != 45 {
		t.Errorf("expected 45 panels, got %d", len(grafana.Panels))
	}

	unsupportedCount := 0
	for _, w := range auditLogger.GetWarnings() {
		if w.Severity == "unsupported" {
			unsupportedCount++
		}
	}

	if unsupportedCount < 4 {
		t.Errorf("expected at least 4 unsupported warnings (anomalous, watchdog, forecast, predict), got %d", unsupportedCount)
	}

	for _, panel := range grafana.Panels {
		if panel.ID == 0 {
			t.Error("panel has ID 0, expected non-zero")
		}

		if panel.Title == "" {
			t.Errorf("panel %d has empty title", panel.ID)
		}

		if panel.Type == "" {
			t.Errorf("panel %d has empty type", panel.ID)
		}

		if panel.GridPos.W <= 0 || panel.GridPos.H <= 0 {
			t.Errorf("panel %d has invalid dimensions: w=%d, h=%d", panel.ID, panel.GridPos.W, panel.GridPos.H)
		}

		if panel.GridPos.X < 0 || panel.GridPos.Y < 0 {
			t.Errorf("panel %d has negative position: x=%d, y=%d", panel.ID, panel.GridPos.X, panel.GridPos.Y)
		}

		if len(panel.Targets) > 0 {
			for _, target := range panel.Targets {
				if target.RefID == "" {
					t.Errorf("panel %d target has empty refId", panel.ID)
				}

				if target.Datasource.Type != "prometheus" {
					t.Errorf("panel %d target has wrong datasource type: %s", panel.ID, target.Datasource.Type)
				}

				if target.Datasource.UID != "prometheus" {
					t.Errorf("panel %d target has wrong datasource UID: %s", panel.ID, target.Datasource.UID)
				}
			}
		}
	}
}

func TestE2E_ComplexDashboard_WidgetTypeMappings(t *testing.T) {
	grafana, _, err := runMigration(t, 	testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	typeMap := map[string]string{}
	for _, panel := range grafana.Panels {
		typeMap[panel.Title] = panel.Type
	}

	expectedMappings := map[string]string{
		"CPU Usage - All Hosts":    "timeseries",
		"Disk Utilization":         "stat",
		"Top Hosts by CPU":         "bargauge",
		"Host Map":                 "heatmap",
		"Distribution":             "histogram",
		"Change Widget":            "timeseries",
		"Check Status":             "stat",
		"Note Widget":              "text",
		"Service Map":              "nodeGraph",
		"Query Table":              "table",
		"Log Stream":               "logs",
		"Event Stream":             "logs",
		"Event Timeline":           "logs",
		"Geomap":                   "geomap",
		"Group Widget":             "row",
	}

	for title, expectedType := range expectedMappings {
		actualType, ok := typeMap[title]
		if !ok {
			t.Errorf("missing panel: %s", title)
			continue
		}
		if actualType != expectedType {
			t.Errorf("panel %q: expected type %q, got %q", title, expectedType, actualType)
		}
	}
}

func TestE2E_ComplexDashboard_AggregationFunctions(t *testing.T) {
	grafana, _, err := runMigration(t, 	testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	panelExprs := map[string]string{}
	for _, panel := range grafana.Panels {
		if len(panel.Targets) > 0 {
			panelExprs[panel.Title] = panel.Targets[0].Expr
		}
	}

	tests := []struct {
		panelTitle    string
		expectContain string
	}{
		{"CPU Usage - All Hosts", "avg("},
		{"Memory Pressure", "max("},
		{"Disk Utilization", "sum("},
		{"Disk Free Space", "min("},
	}

	for _, tt := range tests {
		expr, ok := panelExprs[tt.panelTitle]
		if !ok {
			t.Errorf("missing panel: %s", tt.panelTitle)
			continue
		}
		if !strings.HasPrefix(expr, tt.expectContain) {
			t.Errorf("panel %q: expected expr to start with %q, got %q", tt.panelTitle, tt.expectContain, expr)
		}
	}

	uptimeExpr, ok := panelExprs["Uptime"]
	if ok && uptimeExpr != "" {
		if strings.HasPrefix(uptimeExpr, "last(") {
			t.Error("Uptime panel should not have last() wrapper")
		}
	}
}

func TestE2E_ComplexDashboard_TimeFunctions(t *testing.T) {
	grafana, _, err := runMigration(t, 	testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	panelExprs := map[string]string{}
	for _, panel := range grafana.Panels {
		if len(panel.Targets) > 0 {
			panelExprs[panel.Title] = panel.Targets[0].Expr
		}
	}

	tests := []struct {
		panelTitle    string
		expectContain string
	}{
		{"Load Average 1m", "[5m]"},
		{"Load Average 5m", "[10m]"},
		{"Load Average 15m", "[15m]"},
		{"Request Count (Counter)", "increase("},
	}

	for _, tt := range tests {
		expr, ok := panelExprs[tt.panelTitle]
		if !ok {
			t.Errorf("missing panel: %s", tt.panelTitle)
			continue
		}
		if !strings.Contains(expr, tt.expectContain) {
			t.Errorf("panel %q: expected expr to contain %q, got %q", tt.panelTitle, tt.expectContain, expr)
		}
	}
}

func TestE2E_ComplexDashboard_UnsupportedFunctions(t *testing.T) {
	grafana, auditLogger, err := runMigration(t, 	testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	unsupportedPanels := map[string]bool{
		"Anomaly Detection - CPU": true,
		"Watchdog Alert":          true,
		"Forecast - Disk Growth":  true,
		"ML-Based Prediction":     true,
	}

	for _, panel := range grafana.Panels {
		if unsupportedPanels[panel.Title] {
			if len(panel.Targets) > 0 && panel.Targets[0].Expr != "" {
				t.Errorf("unsupported panel %q should have empty query, got %q", panel.Title, panel.Targets[0].Expr)
			}
		}
	}

	warnings := auditLogger.GetWarnings()
	unsupportedCount := 0
	for _, w := range warnings {
		if w.Severity == "unsupported" {
			unsupportedCount++
		}
	}

	if unsupportedCount != 4 {
		t.Errorf("expected 4 unsupported warnings, got %d", unsupportedCount)
	}
}

func TestE2E_ComplexDashboard_TagTranslation(t *testing.T) {
	grafana, _, err := runMigration(t, 	testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	for _, panel := range grafana.Panels {
		if len(panel.Targets) > 0 {
			expr := panel.Targets[0].Expr
			if strings.Contains(expr, "{") && strings.Contains(expr, "}") {
				if strings.Contains(expr, ":") && !strings.Contains(expr, "=") {
					t.Errorf("panel %q: tags not translated properly, expr: %s", panel.Title, expr)
				}
			}
		}
	}
}

func TestE2E_ComplexDashboard_GridPositions(t *testing.T) {
	grafana, _, err := runMigration(t, 	testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	for _, panel := range grafana.Panels {
		if panel.GridPos.W%2 != 0 {
			t.Errorf("panel %d: width %d is not even (should be 12-col -> 24-col mapped)", panel.ID, panel.GridPos.W)
		}

		if panel.GridPos.W > 24 {
			t.Errorf("panel %d: width %d exceeds 24-column grid", panel.ID, panel.GridPos.W)
		}
	}
}

func TestE2E_ComplexDashboard_AuditReports(t *testing.T) {
	_, auditLogger, err := runMigration(t, 	testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	tmpDir := t.TempDir()
	htmlPath := filepath.Join(tmpDir, "migration_debt.html")
	txtPath := filepath.Join(tmpDir, "migration_debt.txt")

	if err := auditLogger.GenerateHTMLReport(htmlPath); err != nil {
		t.Fatalf("failed to generate HTML report: %v", err)
	}

	if err := auditLogger.GenerateTextReport(txtPath); err != nil {
		t.Fatalf("failed to generate text report: %v", err)
	}

	htmlContent, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatalf("failed to read HTML report: %v", err)
	}

	txtContent, err := os.ReadFile(txtPath)
	if err != nil {
		t.Fatalf("failed to read text report: %v", err)
	}

	if len(htmlContent) == 0 {
		t.Error("HTML report is empty")
	}

	if len(txtContent) == 0 {
		t.Error("text report is empty")
	}

	if !strings.Contains(string(htmlContent), "<!DOCTYPE html>") {
		t.Error("HTML report missing DOCTYPE")
	}

	if !strings.Contains(string(htmlContent), "Migration Debt Report") {
		t.Error("HTML report missing title")
	}

	if !strings.Contains(string(txtContent), "Migration Debt Report") {
		t.Error("text report missing title")
	}

	if !strings.Contains(string(htmlContent), "anomalous") || !strings.Contains(string(htmlContent), "watchdog") || !strings.Contains(string(htmlContent), "forecast") {
		t.Error("HTML report missing unsupported function references")
	}
}

func TestE2E_InvalidInput(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
	}{
		{
			name:        "malformed JSON",
			input:       `{not valid json}`,
			expectError: true,
		},
		{
			name:        "missing title",
			input:       `{"widgets": []}`,
			expectError: true,
		},
		{
			name:        "missing widgets",
			input:       `{"title": "Test"}`,
			expectError: true,
		},
		{
			name:        "empty object",
			input:       `{}`,
			expectError: true,
		},
		{
			name:        "not JSON at all",
			input:       `this is not json`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpFile := filepath.Join(t.TempDir(), "input.json")
			if err := os.WriteFile(tmpFile, []byte(tt.input), 0644); err != nil {
				t.Fatalf("failed to write temp file: %v", err)
			}

			_, _, err := runMigration(t, tmpFile, nil)
			if tt.expectError && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestE2E_EmptyDashboard(t *testing.T) {
	input := `{"title": "Empty Dashboard", "widgets": []}`
	tmpFile := filepath.Join(t.TempDir(), "empty.json")
	if err := os.WriteFile(tmpFile, []byte(input), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	grafana, _, err := runMigration(t, tmpFile, nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	if grafana.Title != "Empty Dashboard" {
		t.Errorf("expected title 'Empty Dashboard', got %q", grafana.Title)
	}

	if len(grafana.Panels) != 0 {
		t.Errorf("expected 0 panels, got %d", len(grafana.Panels))
	}
}

func TestE2E_MetricMapping(t *testing.T) {
	mapping := map[string]string{
		"system.cpu.idle": "custom_cpu_idle",
		"system.mem.used": "custom_mem_used",
	}

	grafana, _, err := runMigration(t, 	testdataPath("sample_dashboard.json"), mapping)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	foundCPU := false
	foundMem := false
	for _, panel := range grafana.Panels {
		if len(panel.Targets) > 0 {
			expr := panel.Targets[0].Expr
			if strings.Contains(expr, "custom_cpu_idle") {
				foundCPU = true
			}
			if strings.Contains(expr, "custom_mem_used") {
				foundMem = true
			}
		}
	}

	if !foundCPU {
		t.Error("expected custom CPU metric mapping to be applied")
	}

	if !foundMem {
		t.Error("expected custom memory metric mapping to be applied")
	}
}

func TestE2E_OutputIsValidGrafanaJSON(t *testing.T) {
	grafana, _, err := runMigration(t, 	testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	output, err := json.Marshal(grafana)
	if err != nil {
		t.Fatalf("failed to marshal output: %v", err)
	}

	var parsed GrafanaOutput
	if err := json.Unmarshal(output, &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	if parsed.SchemaVersion == 0 {
		t.Error("schemaVersion should be non-zero")
	}

	if parsed.Title == "" {
		t.Error("title should not be empty")
	}

	if parsed.Time == nil {
		t.Error("time should not be nil")
	}

	if parsed.Time["from"] == "" || parsed.Time["to"] == "" {
		t.Error("time range should have from and to")
	}
}

func TestE2E_AllWidgetTypesMapped(t *testing.T) {
	grafana, _, err := runMigration(t, 	testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	knownTypes := map[string]bool{
		"timeseries":  true,
		"stat":        true,
		"bargauge":    true,
		"heatmap":     true,
		"histogram":   true,
		"text":        true,
		"nodeGraph":   true,
		"table":       true,
		"logs":        true,
		"geomap":      true,
		"row":         true,
		"alertlist":   true,
	}

	for _, panel := range grafana.Panels {
		if !knownTypes[panel.Type] {
			t.Errorf("panel %q has unknown type: %s", panel.Title, panel.Type)
		}
	}
}

func TestE2E_ComplexDashboard_AllMetricsPresent(t *testing.T) {
	mapping := loadDefaultMapping(t)
	grafana, _, err := runMigration(t, testdataPath("complex_dashboard.json"), mapping)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	expectedMetrics := []string{
		"node_cpu_seconds_total",
		"node_memory_MemTotal_bytes",
		"node_memory_MemFree_bytes",
		"node_memory_Cached_bytes",
		"node_memory_Buffers_bytes",
		"node_filesystem_size_bytes",
		"node_filesystem_avail_bytes",
		"node_disk_reads_completed_total",
		"node_disk_writes_completed_total",
		"node_load1",
		"node_load5",
		"node_load15",
		"node_network_receive_bytes_total",
		"node_network_transmit_bytes_total",
		"node_network_receive_packets_total",
		"node_network_transmit_packets_total",
		"node_time_seconds",
		"node_memory_SwapTotal_bytes",
		"node_memory_SwapFree_bytes",
	}

	allExprs := []string{}
	for _, panel := range grafana.Panels {
		if len(panel.Targets) > 0 {
			allExprs = append(allExprs, panel.Targets[0].Expr)
		}
	}

	allExprsCombined := strings.Join(allExprs, " ")
	for _, metric := range expectedMetrics {
		if !strings.Contains(allExprsCombined, metric) {
			t.Errorf("expected metric %q not found in output", metric)
		}
	}
}
