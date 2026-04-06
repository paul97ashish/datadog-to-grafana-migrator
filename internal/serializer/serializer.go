package serializer

import (
	"encoding/json"
	"fmt"

	"github.com/observability-porter/porter/internal/ir"
)

type GrafanaDashboard struct {
	SchemaVersion      int                `json:"schemaVersion"`
	Title              string             `json:"title"`
	UID                string             `json:"uid"`
	Time               GrafanaTime        `json:"time"`
	Panels             []GrafanaPanel     `json:"panels"`
	Refresh            string             `json:"refresh"`
	Timezone           string             `json:"timezone"`
	Templating         GrafanaTemplating  `json:"templating"`
	Annotations        GrafanaAnnotations `json:"annotations"`
	Editable           bool               `json:"editable"`
	FiscalYearStartMonth int              `json:"fiscalYearStartMonth"`
	GraphTooltip       int                `json:"graphTooltip"`
	LiveNow            bool               `json:"liveNow"`
	Style              string             `json:"style"`
	Tags               []string           `json:"tags"`
}

type GrafanaTime struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type GrafanaPanel struct {
	ID          int                    `json:"id"`
	Title       string                 `json:"title"`
	Type        string                 `json:"type"`
	GridPos     GrafanaGridPos         `json:"gridPos"`
	Targets     []GrafanaTarget        `json:"targets,omitempty"`
	FieldConfig GrafanaFieldConfig     `json:"fieldConfig"`
	Options     map[string]interface{} `json:"options"`
}

type GrafanaGridPos struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

type GrafanaTarget struct {
	Expr         string               `json:"expr"`
	RefID        string               `json:"refId"`
	LegendFormat string               `json:"legendFormat,omitempty"`
	Datasource   GrafanaDatasourceRef `json:"datasource"`
}

type GrafanaDatasourceRef struct {
	Type string `json:"type"`
	UID  string `json:"uid"`
}

type GrafanaFieldConfig struct {
	Defaults  map[string]interface{} `json:"defaults"`
	Overrides []interface{}          `json:"overrides"`
}

type GrafanaTemplating struct {
	List []interface{} `json:"list"`
}

type GrafanaAnnotations struct {
	List []interface{} `json:"list"`
}

type Serializer struct{}

func New() *Serializer {
	return &Serializer{}
}

func (s *Serializer) Serialize(dashboard *ir.DashboardIR) ([]byte, error) {
	if err := dashboard.Validate(); err != nil {
		return nil, fmt.Errorf("invalid dashboard IR: %w", err)
	}

	grafana := GrafanaDashboard{
		SchemaVersion:      40,
		Title:              dashboard.Title,
		UID:                "migrated-from-datadog",
		Time: GrafanaTime{
			From: dashboard.TimeRange.From,
			To:   dashboard.TimeRange.To,
		},
		Refresh:            "5s",
		Timezone:           "browser",
		Templating:         GrafanaTemplating{List: []interface{}{}},
		Annotations:        GrafanaAnnotations{List: []interface{}{}},
		Editable:           true,
		FiscalYearStartMonth: 0,
		GraphTooltip:       0,
		LiveNow:            false,
		Style:              "dark",
		Tags:               []string{"migrated", "datadog"},
	}

	for _, panel := range dashboard.Panels {
		grafanaPanel := GrafanaPanel{
			ID:    panel.ID,
			Title: panel.Title,
			Type:  panel.Type,
			GridPos: GrafanaGridPos{
				X: panel.GridPos.X,
				Y: panel.GridPos.Y,
				W: panel.GridPos.W,
				H: panel.GridPos.H,
			},
			FieldConfig: GrafanaFieldConfig{
				Defaults:  map[string]interface{}{},
				Overrides: []interface{}{},
			},
			Options: map[string]interface{}{},
		}

		if panel.Query.Expr != "" {
			grafanaPanel.Targets = []GrafanaTarget{
				{
					Expr:         panel.Query.Expr,
					RefID:        panel.Query.RefID,
					LegendFormat: panel.Query.Legend,
					Datasource: GrafanaDatasourceRef{
						Type: "prometheus",
						UID:  "prometheus",
					},
				},
			}
		}

		grafana.Panels = append(grafana.Panels, grafanaPanel)
	}

	return json.MarshalIndent(grafana, "", "  ")
}
