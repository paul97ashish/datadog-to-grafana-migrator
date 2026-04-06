package ir

import "fmt"

type DashboardIR struct {
	Title     string
	Panels    []PanelIR
	TimeRange TimeRangeIR
	Tags      map[string]string
}

func (d *DashboardIR) Validate() error {
	if d.Title == "" {
		return fmt.Errorf("dashboard title cannot be empty")
	}
	for i, panel := range d.Panels {
		if err := panel.Validate(); err != nil {
			return fmt.Errorf("panel %d validation failed: %w", i, err)
		}
	}
	return nil
}

func (d *DashboardIR) AddPanel(panel PanelIR) {
	d.Panels = append(d.Panels, panel)
}

func (d *DashboardIR) PanelCount() int {
	return len(d.Panels)
}
