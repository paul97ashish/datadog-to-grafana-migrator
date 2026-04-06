package ir

import (
	"testing"
)

func TestDashboardIRValidate(t *testing.T) {
	tests := []struct {
		name      string
		dashboard DashboardIR
		wantErr   bool
	}{
		{
			name: "valid dashboard",
			dashboard: DashboardIR{
				Title: "Test",
				Panels: []PanelIR{
					{ID: 1, Title: "Panel", Type: "timeseries", GridPos: GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
				},
			},
			wantErr: false,
		},
		{
			name:      "empty title",
			dashboard: DashboardIR{Title: "", Panels: []PanelIR{}},
			wantErr:   true,
		},
		{
			name: "invalid panel",
			dashboard: DashboardIR{
				Title: "Test",
				Panels: []PanelIR{
					{ID: 1, Title: "", Type: "timeseries", GridPos: GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
				},
			},
			wantErr: true,
		},
		{
			name: "empty panels",
			dashboard: DashboardIR{
				Title:   "Test",
				Panels:  []PanelIR{},
				TimeRange: TimeRangeIR{From: "now-1h", To: "now"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.dashboard.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPanelIRValidate(t *testing.T) {
	tests := []struct {
		name    string
		panel   PanelIR
		wantErr bool
	}{
		{
			name:    "valid panel",
			panel:   PanelIR{ID: 1, Title: "CPU", Type: "timeseries", GridPos: GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
			wantErr: false,
		},
		{
			name:    "empty title",
			panel:   PanelIR{ID: 1, Title: "", Type: "timeseries", GridPos: GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
			wantErr: true,
		},
		{
			name:    "empty type",
			panel:   PanelIR{ID: 1, Title: "CPU", Type: "", GridPos: GridPositionIR{X: 0, Y: 0, W: 12, H: 4}},
			wantErr: true,
		},
		{
			name:    "zero width",
			panel:   PanelIR{ID: 1, Title: "CPU", Type: "timeseries", GridPos: GridPositionIR{X: 0, Y: 0, W: 0, H: 4}},
			wantErr: true,
		},
		{
			name:    "zero height",
			panel:   PanelIR{ID: 1, Title: "CPU", Type: "timeseries", GridPos: GridPositionIR{X: 0, Y: 0, W: 12, H: 0}},
			wantErr: true,
		},
		{
			name:    "negative width",
			panel:   PanelIR{ID: 1, Title: "CPU", Type: "timeseries", GridPos: GridPositionIR{X: 0, Y: 0, W: -1, H: 4}},
			wantErr: true,
		},
		{
			name:    "negative height",
			panel:   PanelIR{ID: 1, Title: "CPU", Type: "timeseries", GridPos: GridPositionIR{X: 0, Y: 0, W: 12, H: -1}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.panel.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestQueryIRValidate(t *testing.T) {
	tests := []struct {
		name    string
		query   QueryIR
		wantErr bool
	}{
		{
			name:    "valid query",
			query:   QueryIR{Expr: "avg(node_cpu_seconds_total)", RefID: "A"},
			wantErr: false,
		},
		{
			name:    "empty expression",
			query:   QueryIR{Expr: "", RefID: "A"},
			wantErr: true,
		},
		{
			name:    "valid with legend",
			query:   QueryIR{Expr: "avg(node_cpu_seconds_total)", Legend: "{{instance}}", RefID: "A"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.query.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMetricIRValidate(t *testing.T) {
	tests := []struct {
		name    string
		metric  MetricIR
		wantErr bool
	}{
		{
			name:    "valid metric",
			metric:  MetricIR{Name: "node_cpu_seconds_total"},
			wantErr: false,
		},
		{
			name:    "empty name",
			metric:  MetricIR{Name: ""},
			wantErr: true,
		},
		{
			name:    "with aggregator",
			metric:  MetricIR{Name: "node_cpu_seconds_total", Aggregator: "avg"},
			wantErr: false,
		},
		{
			name:    "with tags",
			metric:  MetricIR{Name: "node_cpu_seconds_total", Tags: map[string]string{"host": "server1"}},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.metric.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTimeRangeIRValidate(t *testing.T) {
	tests := []struct {
		name      string
		timeRange TimeRangeIR
		wantErr   bool
	}{
		{
			name:      "valid range",
			timeRange: TimeRangeIR{From: "now-1h", To: "now"},
			wantErr:   false,
		},
		{
			name:      "empty from",
			timeRange: TimeRangeIR{From: "", To: "now"},
			wantErr:   true,
		},
		{
			name:      "empty to",
			timeRange: TimeRangeIR{From: "now-1h", To: ""},
			wantErr:   true,
		},
		{
			name:      "both empty",
			timeRange: TimeRangeIR{From: "", To: ""},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.timeRange.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGridPositionIRValidate(t *testing.T) {
	tests := []struct {
		name      string
		gridPos   GridPositionIR
		wantErr   bool
	}{
		{
			name:      "valid position",
			gridPos:   GridPositionIR{X: 0, Y: 0, W: 12, H: 4},
			wantErr:   false,
		},
		{
			name:      "zero width",
			gridPos:   GridPositionIR{X: 0, Y: 0, W: 0, H: 4},
			wantErr:   true,
		},
		{
			name:      "zero height",
			gridPos:   GridPositionIR{X: 0, Y: 0, W: 12, H: 0},
			wantErr:   true,
		},
		{
			name:      "negative x",
			gridPos:   GridPositionIR{X: -1, Y: 0, W: 12, H: 4},
			wantErr:   true,
		},
		{
			name:      "negative y",
			gridPos:   GridPositionIR{X: 0, Y: -1, W: 12, H: 4},
			wantErr:   true,
		},
		{
			name:      "large position",
			gridPos:   GridPositionIR{X: 100, Y: 200, W: 24, H: 10},
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.gridPos.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDashboardIRAddPanel(t *testing.T) {
	d := &DashboardIR{Title: "Test"}

	d.AddPanel(PanelIR{ID: 1, Title: "Panel 1", Type: "timeseries", GridPos: GridPositionIR{X: 0, Y: 0, W: 12, H: 4}})
	if d.PanelCount() != 1 {
		t.Errorf("expected 1 panel, got %d", d.PanelCount())
	}

	d.AddPanel(PanelIR{ID: 2, Title: "Panel 2", Type: "stat", GridPos: GridPositionIR{X: 0, Y: 4, W: 12, H: 4}})
	if d.PanelCount() != 2 {
		t.Errorf("expected 2 panels, got %d", d.PanelCount())
	}

	if d.Panels[0].ID != 1 || d.Panels[1].ID != 2 {
		t.Error("panels not added in correct order")
	}
}

func TestDashboardIRPanelCount(t *testing.T) {
	d := &DashboardIR{Title: "Test", Panels: []PanelIR{}}
	if d.PanelCount() != 0 {
		t.Errorf("expected 0 panels, got %d", d.PanelCount())
	}

	d.Panels = append(d.Panels, PanelIR{ID: 1, Title: "P1", Type: "timeseries", GridPos: GridPositionIR{X: 0, Y: 0, W: 12, H: 4}})
	if d.PanelCount() != 1 {
		t.Errorf("expected 1 panel, got %d", d.PanelCount())
	}
}
