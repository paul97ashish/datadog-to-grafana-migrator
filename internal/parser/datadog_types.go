package parser

type DatadogDashboard struct {
	ID      string            `json:"id"`
	Title   string            `json:"title"`
	Widgets []DatadogWidget   `json:"widgets"`
	Layout  map[string]int    `json:"layout"`
}

type DatadogWidget struct {
	ID         int                    `json:"id"`
	Title      string                 `json:"title"`
	Definition DatadogDefinition      `json:"definition"`
	Layout     map[string]int         `json:"layout"`
}

type DatadogDefinition struct {
	Type    string           `json:"type"`
	Title   string           `json:"title"`
	Queries []DatadogQuery   `json:"requests"`
}

type DatadogQuery struct {
	Query      string `json:"q"`
	Aggregator string `json:"aggregator"`
	DataSource string `json:"data_source"`
}
