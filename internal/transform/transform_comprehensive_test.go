package transform

import (
	"strings"
	"testing"

	"github.com/observability-porter/porter/internal/audit"
	"github.com/observability-porter/porter/internal/ir"
)

func TestDetectUnsupportedFunction(t *testing.T) {
	tr := New(nil, audit.New())

	tests := []struct {
		expr     string
		expected string
	}{
		{"avg:anomalous(system.cpu.idle)", "anomalous"},
		{"avg:anomaly(system.cpu.idle)", "anomaly"},
		{"avg:watchdog(system.mem.used)", "watchdog"},
		{"avg:forecast(system.disk.used)", "forecast"},
		{"avg:predict(system.load.1)", "predict"},
		{"avg:ml(system.cpu.idle)", "ml"},
		{"avg:trend(system.cpu.idle)", "trend"},
		{"avg:seasonal(system.cpu.idle)", "seasonal"},
		{"avg:system.cpu.idle", ""},
		{"sum:system.mem.used{host:server1}", ""},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			result := tr.detectUnsupportedFunction(tt.expr)
			if result != tt.expected {
				t.Errorf("detectUnsupportedFunction(%q) = %q, want %q", tt.expr, result, tt.expected)
			}
		})
	}
}

func TestResolveMetricNameSubstringPriority(t *testing.T) {
	mapping := map[string]string{
		"system.cpu.idle":       "node_cpu_seconds_total",
		"system.cpu":            "node_cpu",
		"system.cpu.nice":       "node_cpu_seconds_total",
		"system.cpu.guest_nice": "node_cpu_guest_nice_total",
		"redis.keys":            "redis_db_keys",
		"redis.keyspace.hits":   "redis_keyspace_hits",
	}

	tr := New(mapping, audit.New())

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "longer key matches first",
			input:    "avg:system.cpu.guest_nice{host:server1}",
			expected: "avg(node_cpu_guest_nice_total{host=\"server1\"})",
		},
		{
			name:     "specific key over generic",
			input:    "avg:system.cpu.nice{host:server1}",
			expected: "avg(node_cpu_seconds_total{host=\"server1\"})",
		},
		{
			name:     "keyspace over keys",
			input:    "sum:redis.keyspace.hits{instance:redis1}",
			expected: "sum(redis_keyspace_hits{instance=\"redis1\"})",
		},
		{
			name:     "generic key still works",
			input:    "avg:system.cpu.idle{host:server1}",
			expected: "avg(node_cpu_seconds_total{host=\"server1\"})",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tr.resolveMetricName(tt.input)
			result = tr.translateAggregation(result)
			result = tr.translateTags(result)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestResolveMetricNameEmptyMapping(t *testing.T) {
	tr := New(nil, audit.New())

	result := tr.resolveMetricName("avg:custom.metric{host:server1}")
	if result != "avg:custom.metric{host:server1}" {
		t.Errorf("expected passthrough, got %q", result)
	}
}

func TestResolveMetricNameEmptyExpression(t *testing.T) {
	mapping := map[string]string{"system.cpu.idle": "node_cpu_seconds_total"}
	tr := New(mapping, audit.New())

	result := tr.resolveMetricName("")
	if result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}

func TestTranslateAggregationUnknownPrefix(t *testing.T) {
	tr := New(nil, audit.New())

	result := tr.translateAggregation("custom:system.metric")
	if result != "custom:system.metric" {
		t.Errorf("expected passthrough, got %q", result)
	}
}

func TestTranslateTimeFunctionsNoMatch(t *testing.T) {
	tr := New(nil, audit.New())

	result := tr.translateTimeFunctions("avg(node_cpu_seconds_total)")
	if result != "avg(node_cpu_seconds_total)" {
		t.Errorf("expected passthrough, got %q", result)
	}
}

func TestTranslateTagsNoTags(t *testing.T) {
	tr := New(nil, audit.New())

	result := tr.translateTags("avg(node_cpu_seconds_total)")
	if result != "avg(node_cpu_seconds_total)" {
		t.Errorf("expected passthrough, got %q", result)
	}
}

func TestTranslateTagsEmptyTags(t *testing.T) {
	tr := New(nil, audit.New())

	result := tr.translateTags("avg(node_cpu_seconds_total{})")
	if result != "avg(node_cpu_seconds_total{})" {
		t.Errorf("expected empty tags preserved, got %q", result)
	}
}

func TestTransformEmptyExpression(t *testing.T) {
	auditLogger := audit.New()
	tr := New(nil, auditLogger)

	dashboard := &ir.DashboardIR{
		Title: "Test",
		Panels: []ir.PanelIR{
			{ID: 1, Title: "Panel", Type: "timeseries", Query: ir.QueryIR{Expr: "", RefID: "A"}, GridPos: ir.GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
		},
	}

	if err := tr.Transform(dashboard); err != nil {
		t.Fatalf("Transform() error = %v", err)
	}

	if dashboard.Panels[0].Query.Expr != "" {
		t.Errorf("expected empty expression preserved, got %q", dashboard.Panels[0].Query.Expr)
	}

	if auditLogger.WarningCount() != 0 {
		t.Errorf("expected no warnings, got %d", auditLogger.WarningCount())
	}
}

func TestTransformMultiplePanels(t *testing.T) {
	mapping := map[string]string{
		"system.cpu.idle": "node_cpu_seconds_total",
		"system.mem.used": "node_memory_MemTotal_bytes",
	}
	auditLogger := audit.New()
	tr := New(mapping, auditLogger)

	dashboard := &ir.DashboardIR{
		Title: "Test",
		Panels: []ir.PanelIR{
			{ID: 1, Title: "CPU", Type: "timeseries", Query: ir.QueryIR{Expr: "avg:system.cpu.idle{host:s1}", RefID: "A"}, GridPos: ir.GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
			{ID: 2, Title: "Mem", Type: "timeseries", Query: ir.QueryIR{Expr: "avg:system.mem.used{host:s1}", RefID: "A"}, GridPos: ir.GridPositionIR{X: 0, Y: 4, W: 12, H: 4}},
			{ID: 3, Title: "Anomaly", Type: "timeseries", Query: ir.QueryIR{Expr: "avg:watchdog(system.cpu.idle)", RefID: "A"}, GridPos: ir.GridPositionIR{X: 0, Y: 8, W: 12, H: 4}},
		},
	}

	if err := tr.Transform(dashboard); err != nil {
		t.Fatalf("Transform() error = %v", err)
	}

	if len(dashboard.Panels) != 3 {
		t.Fatalf("expected 3 panels, got %d", len(dashboard.Panels))
	}

	if !strings.Contains(dashboard.Panels[0].Query.Expr, "node_cpu_seconds_total") {
		t.Errorf("panel 0 should contain node_cpu_seconds_total, got %q", dashboard.Panels[0].Query.Expr)
	}

	if !strings.Contains(dashboard.Panels[1].Query.Expr, "node_memory_MemTotal_bytes") {
		t.Errorf("panel 1 should contain node_memory_MemTotal_bytes, got %q", dashboard.Panels[1].Query.Expr)
	}

	if dashboard.Panels[2].Query.Expr != "" {
		t.Errorf("panel 2 (unsupported) should have empty expr, got %q", dashboard.Panels[2].Query.Expr)
	}

	if auditLogger.WarningCount() != 1 {
		t.Errorf("expected 1 warning, got %d", auditLogger.WarningCount())
	}
}

func TestTransformRollupMultipleValues(t *testing.T) {
	auditLogger := audit.New()
	tr := New(nil, auditLogger)

	dashboard := &ir.DashboardIR{
		Title: "Test",
		Panels: []ir.PanelIR{
			{ID: 1, Title: "Panel", Type: "timeseries", Query: ir.QueryIR{Expr: "avg:system.load.1{host:s1}.rollup(5m)", RefID: "A"}, GridPos: ir.GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
		},
	}

	if err := tr.Transform(dashboard); err != nil {
		t.Fatalf("Transform() error = %v", err)
	}

	expected := "avg(system.load.1{host=\"s1\"}[5m])"
	if dashboard.Panels[0].Query.Expr != expected {
		t.Errorf("expected %q, got %q", expected, dashboard.Panels[0].Query.Expr)
	}
}

func TestTransformAsCountWithRollup(t *testing.T) {
	auditLogger := audit.New()
	tr := New(nil, auditLogger)

	dashboard := &ir.DashboardIR{
		Title: "Test",
		Panels: []ir.PanelIR{
			{ID: 1, Title: "Panel", Type: "timeseries", Query: ir.QueryIR{Expr: "sum:system.net.bytes_rcvd{host:s1}.rollup(1m).as_count()", RefID: "A"}, GridPos: ir.GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
		},
	}

	if err := tr.Transform(dashboard); err != nil {
		t.Fatalf("Transform() error = %v", err)
	}

	expr := dashboard.Panels[0].Query.Expr
	if !strings.Contains(expr, "increase(") {
		t.Errorf("expected increase() wrapper, got %q", expr)
	}
	if !strings.Contains(expr, "[1m]") {
		t.Errorf("expected [1m] range vector, got %q", expr)
	}
}

func TestTransformTagsWithMultipleLabels(t *testing.T) {
	auditLogger := audit.New()
	tr := New(nil, auditLogger)

	dashboard := &ir.DashboardIR{
		Title: "Test",
		Panels: []ir.PanelIR{
			{ID: 1, Title: "Panel", Type: "timeseries", Query: ir.QueryIR{Expr: "avg:system.cpu.idle{host:server1,env:production,region:us-east-1}", RefID: "A"}, GridPos: ir.GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
		},
	}

	if err := tr.Transform(dashboard); err != nil {
		t.Fatalf("Transform() error = %v", err)
	}

	expr := dashboard.Panels[0].Query.Expr
	if !strings.Contains(expr, `host="server1"`) {
		t.Errorf("expected host tag, got %q", expr)
	}
	if !strings.Contains(expr, `env="production"`) {
		t.Errorf("expected env tag, got %q", expr)
	}
	if !strings.Contains(expr, `region="us-east-1"`) {
		t.Errorf("expected region tag, got %q", expr)
	}
}

func TestTransformUnsupportedFunctionAuditEntry(t *testing.T) {
	auditLogger := audit.New()
	tr := New(nil, auditLogger)

	dashboard := &ir.DashboardIR{
		Title: "Test",
		Panels: []ir.PanelIR{
			{ID: 1, Title: "Panel", Type: "timeseries", Query: ir.QueryIR{Expr: "avg:anomalous(system.cpu.idle{host:s1})", RefID: "A"}, GridPos: ir.GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
		},
	}

	if err := tr.Transform(dashboard); err != nil {
		t.Fatalf("Transform() error = %v", err)
	}

	warnings := auditLogger.GetWarnings()
	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d", len(warnings))
	}

	if warnings[0].Severity != "unsupported" {
		t.Errorf("expected severity 'unsupported', got %q", warnings[0].Severity)
	}

	if !strings.Contains(warnings[0].Message, "anomalous") {
		t.Errorf("expected message to contain 'anomalous', got %q", warnings[0].Message)
	}

	if warnings[0].WidgetID != 1 {
		t.Errorf("expected widget ID 1, got %d", warnings[0].WidgetID)
	}
}

func TestDetectUnsupportedFunctionCaseInsensitive(t *testing.T) {
	tr := New(nil, audit.New())

	tests := []string{
		"avg:ANOMALOUS(system.cpu.idle)",
		"avg:Anomalous(system.cpu.idle)",
		"avg:WATCHDOG(system.cpu.idle)",
		"avg:Forecast(system.cpu.idle)",
	}

	for _, expr := range tests {
		if !tr.isUnsupportedFunction(expr) {
			t.Errorf("expected %q to be unsupported", expr)
		}
	}
}
