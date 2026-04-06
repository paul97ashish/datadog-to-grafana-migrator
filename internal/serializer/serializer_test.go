package serializer

import (
	"testing"

	"github.com/observability-porter/porter/internal/ir"
)

func TestSerialize(t *testing.T) {
	s := New()

	dashboard := &ir.DashboardIR{
		Title: "Test Dashboard",
		TimeRange: ir.TimeRangeIR{
			From: "now-6h",
			To:   "now",
		},
		Panels: []ir.PanelIR{
			{
				ID:    1,
				Title: "CPU Usage",
				Type:  "timeseries",
				Query: ir.QueryIR{
					Expr:  "avg(node_cpu_seconds_total)",
					RefID: "A",
				},
				GridPos: ir.GridPositionIR{X: 0, Y: 0, W: 12, H: 4},
			},
		},
	}

	output, err := s.Serialize(dashboard)
	if err != nil {
		t.Fatalf("Serialize failed: %v", err)
	}

	if len(output) == 0 {
		t.Error("expected non-empty output")
	}
}

func TestSerializeEmptyTitle(t *testing.T) {
	s := New()

	dashboard := &ir.DashboardIR{
		Title: "",
		Panels: []ir.PanelIR{},
	}

	_, err := s.Serialize(dashboard)
	if err == nil {
		t.Error("expected error for empty title")
	}
}
