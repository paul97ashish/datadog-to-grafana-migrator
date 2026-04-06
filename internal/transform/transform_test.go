package transform

import (
	"testing"

	"github.com/observability-porter/porter/internal/audit"
	"github.com/observability-porter/porter/internal/ir"
)

func TestTranslateAggregation(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"avg prefix", "avg:system.cpu.idle", "avg(system.cpu.idle)"},
		{"max prefix", "max:system.cpu.user", "max(system.cpu.user)"},
		{"min prefix", "min:system.mem.free", "min(system.mem.free)"},
		{"sum prefix", "sum:system.net.bytes_rcvd", "sum(system.net.bytes_rcvd)"},
		{"last prefix (no wrapping)", "last:system.cpu.idle", "system.cpu.idle"},
		{"no prefix", "system.cpu.idle", "system.cpu.idle"},
	}

	tr := New(nil, audit.New())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tr.translateAggregation(tt.input)
			if result != tt.expected {
				t.Errorf("translateAggregation(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestTranslateTimeFunctions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"rollup conversion", "system.cpu.idle.rollup(5m)", "system.cpu.idle[5m]"},
		{"as_count conversion", "system.net.bytes_rcvd.as_count()", "increase(system.net.bytes_rcvd[1m])"},
		{"no time function", "system.cpu.idle", "system.cpu.idle"},
	}

	tr := New(nil, audit.New())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tr.translateTimeFunctions(tt.input)
			if result != tt.expected {
				t.Errorf("translateTimeFunctions(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIsUnsupportedFunction(t *testing.T) {
	tr := New(nil, audit.New())

	unsupported := []string{
		"avg:anomalous(system.cpu.idle)",
		"watchdog(cpu_usage)",
		"forecast(system.mem.used)",
		"predict(system.load.1)",
	}

	for _, expr := range unsupported {
		if !tr.isUnsupportedFunction(expr) {
			t.Errorf("expected %q to be unsupported", expr)
		}
	}

	supported := []string{
		"avg:system.cpu.idle",
		"sum:system.mem.used{host:server1}",
		"max:system.disk.used",
	}

	for _, expr := range supported {
		if tr.isUnsupportedFunction(expr) {
			t.Errorf("expected %q to be supported", expr)
		}
	}
}

func TestTranslateTags(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			"single tag",
			"system.cpu.idle{host:server1}",
			"system.cpu.idle{host=\"server1\"}",
		},
		{
			"multiple tags",
			"system.cpu.idle{host:server1,env:production}",
			"system.cpu.idle{host=\"server1\", env=\"production\"}",
		},
		{
			"no tags",
			"system.cpu.idle",
			"system.cpu.idle",
		},
	}

	tr := New(nil, audit.New())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tr.translateTags(tt.input)
			if result != tt.expected {
				t.Errorf("translateTags(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestTransform(t *testing.T) {
	auditLogger := audit.New()
	mapping := map[string]string{
		"system.cpu.idle": "node_cpu_seconds_total",
	}
	tr := New(mapping, auditLogger)

	dashboard := &ir.DashboardIR{
		Title: "Test Dashboard",
		Panels: []ir.PanelIR{
			{
				ID:    1,
				Title: "CPU Panel",
				Type:  "timeseries",
				Query: ir.QueryIR{
					Expr:  "avg:system.cpu.idle{host:server1}",
					RefID: "A",
				},
				GridPos: ir.GridPositionIR{X: 0, Y: 0, W: 12, H: 4},
			},
			{
				ID:    2,
				Title: "Anomaly Panel",
				Type:  "timeseries",
				Query: ir.QueryIR{
					Expr:  "avg:anomalous(system.cpu.idle)",
					RefID: "A",
				},
				GridPos: ir.GridPositionIR{X: 0, Y: 4, W: 12, H: 4},
			},
		},
	}

	if err := tr.Transform(dashboard); err != nil {
		t.Fatalf("Transform failed: %v", err)
	}

	if dashboard.Panels[0].Query.Expr == "" {
		t.Error("expected first panel to have a query expression")
	}

	if dashboard.Panels[1].Query.Expr != "" {
		t.Error("expected unsupported panel to have empty expression")
	}

	if auditLogger.WarningCount() != 1 {
		t.Errorf("expected 1 warning, got %d", auditLogger.WarningCount())
	}
}
