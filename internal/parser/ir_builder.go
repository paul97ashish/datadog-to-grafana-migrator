package parser

import (
	"github.com/observability-porter/porter/internal/ir"
)

type IRBuilder struct{}

func NewIRBuilder() *IRBuilder {
	return &IRBuilder{}
}

func (b *IRBuilder) Build(dashboard *DatadogDashboard) (*ir.DashboardIR, error) {
	result := &ir.DashboardIR{
		Title: dashboard.Title,
		TimeRange: ir.TimeRangeIR{
			From: "now-1h",
			To:   "now",
		},
		Tags: make(map[string]string),
	}

	for _, widget := range dashboard.Widgets {
		panel, err := b.buildPanel(widget)
		if err != nil {
			continue
		}
		result.AddPanel(*panel)
	}

	return result, nil
}

func (b *IRBuilder) buildPanel(widget DatadogWidget) (*ir.PanelIR, error) {
	panel := &ir.PanelIR{
		ID:    widget.ID,
		Title: widget.Title,
		Type:  b.mapWidgetType(widget.Definition.Type),
		GridPos: ir.GridPositionIR{
			X: widget.Layout["x"],
			Y: widget.Layout["y"],
			W: widget.Layout["w"] * 2,
			H: widget.Layout["h"],
		},
	}

	if len(widget.Definition.Queries) > 0 {
		query := widget.Definition.Queries[0]
		panel.Query = ir.QueryIR{
			Expr:   query.Query,
			RefID:  "A",
			Metrics: []ir.MetricIR{
				{
					Name:       b.extractMetricName(query.Query),
					Aggregator: query.Aggregator,
					Tags:       make(map[string]string),
				},
			},
		}
	}

	return panel, nil
}

func (b *IRBuilder) mapWidgetType(ddType string) string {
	typeMap := map[string]string{
		"timeseries":         "timeseries",
		"query_value":        "stat",
		"toplist":            "bargauge",
		"hostmap":            "heatmap",
		"change":             "timeseries",
		"check_status":       "stat",
		"distribution":       "histogram",
		"event_stream":       "logs",
		"event_timeline":     "logs",
		"geomap":             "geomap",
		"heatmap":            "heatmap",
		"alert_graph":        "alertlist",
		"alert_value":        "alertlist",
		"manage_status":      "stat",
		"note":               "text",
		"service_map":        "nodeGraph",
		"servicestat":        "stat",
		"trace_service":      "nodeGraph",
		"query_table":        "table",
		"log_stream":         "logs",
		"run_workflow":       "text",
		"iframelink":         "text",
		"group":              "row",
		"slo":                "stat",
		"topology":           "nodeGraph",
		"treemap":            "piechart",
		"scatterplot":        "xychart",
		"sunburst":           "piechart",
		"trace_search":       "text",
		"idp_list":           "table",
		"rum_stream":         "logs",
		"ci_pipelines_list":  "table",
		"ci_pipelines":       "text",
		"ci_tests":           "table",
		"security_signal":    "alertlist",
		"audit":              "logs",
		"workflow_executions": "table",
		"appsec":             "text",
		"powerpack":          "row",
		"image":              "text",
		"embed":              "text",
		"free_text":          "text",
		"alert_composite":    "alertlist",
		"composite":          "row",
		"search":             "logs",
	}

	if grafanaType, ok := typeMap[ddType]; ok {
		return grafanaType
	}
	return "timeseries"
}

func (b *IRBuilder) extractMetricName(query string) string {
	if query == "" {
		return ""
	}

	aggregators := []string{"avg:", "max:", "min:", "sum:", "last:", "rollup:"}
	for _, agg := range aggregators {
		if len(query) > len(agg) && query[:len(agg)] == agg {
			query = query[len(agg):]
			break
		}
	}

	if idx := index(query, '{'); idx > 0 {
		return query[:idx]
	}
	if idx := index(query, ' '); idx > 0 {
		return query[:idx]
	}

	return query
}

func index(s string, c byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}
