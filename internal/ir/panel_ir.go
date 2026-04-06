package ir

import "fmt"

type PanelIR struct {
	ID      int
	Title   string
	Type    string
	Query   QueryIR
	GridPos GridPositionIR
}

func (p *PanelIR) Validate() error {
	if p.Title == "" {
		return fmt.Errorf("panel title cannot be empty")
	}
	if p.Type == "" {
		return fmt.Errorf("panel type cannot be empty")
	}
	if p.GridPos.W <= 0 || p.GridPos.H <= 0 {
		return fmt.Errorf("panel dimensions must be positive")
	}
	return nil
}

type QueryIR struct {
	Expr    string
	Legend  string
	RefID   string
	Metrics []MetricIR
}

func (q *QueryIR) Validate() error {
	if q.Expr == "" {
		return fmt.Errorf("query expression cannot be empty")
	}
	return nil
}

type MetricIR struct {
	Name       string
	Aggregator string
	Tags       map[string]string
}

func (m *MetricIR) Validate() error {
	if m.Name == "" {
		return fmt.Errorf("metric name cannot be empty")
	}
	return nil
}

type TimeRangeIR struct {
	From string
	To   string
}

func (t *TimeRangeIR) Validate() error {
	if t.From == "" || t.To == "" {
		return fmt.Errorf("time range must have both from and to values")
	}
	return nil
}

type GridPositionIR struct {
	X int
	Y int
	W int
	H int
}

func (g *GridPositionIR) Validate() error {
	if g.W <= 0 || g.H <= 0 {
		return fmt.Errorf("grid dimensions must be positive")
	}
	if g.X < 0 || g.Y < 0 {
		return fmt.Errorf("grid position cannot be negative")
	}
	return nil
}
