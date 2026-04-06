package parser

import (
	"testing"
)

func TestExtractMetricName(t *testing.T) {
	builder := NewIRBuilder()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple metric", "system.cpu.idle", "system.cpu.idle"},
		{"with aggregator", "avg:system.cpu.idle", "system.cpu.idle"},
		{"with tags", "system.cpu.idle{host:server1}", "system.cpu.idle"},
		{"with space", "system.cpu.idle by host", "system.cpu.idle"},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := builder.extractMetricName(tt.input)
			if result != tt.expected {
				t.Errorf("extractMetricName(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestMapWidgetType(t *testing.T) {
	builder := NewIRBuilder()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"timeseries", "timeseries", "timeseries"},
		{"query_value", "query_value", "stat"},
		{"toplist", "toplist", "bargauge"},
		{"note", "note", "text"},
		{"unknown type", "custom_type", "timeseries"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := builder.mapWidgetType(tt.input)
			if result != tt.expected {
				t.Errorf("mapWidgetType(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParserParse(t *testing.T) {
	p := New()

	validJSON := []byte(`{
		"title": "Test Dashboard",
		"widgets": [
			{
				"id": 1,
				"title": "Test Widget",
				"definition": {
					"type": "timeseries",
					"requests": [
						{"q": "avg:system.cpu.idle", "aggregator": "avg"}
					]
				},
				"layout": {"x": 0, "y": 0, "w": 6, "h": 4}
			}
		]
	}`)

	dashboard, err := p.Parse(validJSON)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if dashboard.Title != "Test Dashboard" {
		t.Errorf("expected title 'Test Dashboard', got %q", dashboard.Title)
	}

	if len(dashboard.Widgets) != 1 {
		t.Errorf("expected 1 widget, got %d", len(dashboard.Widgets))
	}
}

func TestParserParseInvalid(t *testing.T) {
	p := New()

	invalidJSON := []byte(`{"title": "Missing Widgets"}`)
	_, err := p.Parse(invalidJSON)
	if err == nil {
		t.Error("expected error for missing widgets field")
	}

	malformedJSON := []byte(`{not valid json}`)
	_, err = p.Parse(malformedJSON)
	if err == nil {
		t.Error("expected error for malformed JSON")
	}
}
