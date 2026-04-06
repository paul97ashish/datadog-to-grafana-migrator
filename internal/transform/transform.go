package transform

import (
	"regexp"
	"sort"
	"strings"

	"github.com/observability-porter/porter/internal/audit"
	"github.com/observability-porter/porter/internal/ir"
)

var unsupportedFunctions = []string{
	"anomalous",
	"anomaly",
	"watchdog",
	"forecast",
	"predict",
	"ml",
	"trend",
	"seasonal",
}

type Transformer struct {
	mapping map[string]string
	audit   *audit.AuditLogger
}

func New(mapping map[string]string, auditLogger *audit.AuditLogger) *Transformer {
	return &Transformer{
		mapping: mapping,
		audit:   auditLogger,
	}
}

func (t *Transformer) Transform(dashboard *ir.DashboardIR) error {
	for i := range dashboard.Panels {
		if err := t.transformPanel(&dashboard.Panels[i]); err != nil {
			t.audit.AddWarning("error", err.Error(), dashboard.Panels[i].ID)
		}
	}
	return nil
}

func (t *Transformer) transformPanel(panel *ir.PanelIR) error {
	if panel.Query.Expr == "" {
		return nil
	}

	if fn := t.detectUnsupportedFunction(panel.Query.Expr); fn != "" {
		t.audit.AddWarning("unsupported", "Panel uses unsupported Datadog function: "+fn, panel.ID)
		panel.Query.Expr = ""
		return nil
	}

	panel.Query.Expr = t.resolveMetricName(panel.Query.Expr)
	panel.Query.Expr = t.translateAggregation(panel.Query.Expr)
	panel.Query.Expr = t.translateTimeFunctions(panel.Query.Expr)
	panel.Query.Expr = t.translateTags(panel.Query.Expr)

	return nil
}

func (t *Transformer) detectUnsupportedFunction(expr string) string {
	exprLower := strings.ToLower(expr)
	for _, fn := range unsupportedFunctions {
		if strings.Contains(exprLower, fn) {
			return fn
		}
	}
	return ""
}

func (t *Transformer) isUnsupportedFunction(expr string) bool {
	return t.detectUnsupportedFunction(expr) != ""
}

func (t *Transformer) resolveMetricName(expr string) string {
	if t.mapping == nil {
		return expr
	}

	sortedKeys := make([]string, 0, len(t.mapping))
	for k := range t.mapping {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Slice(sortedKeys, func(i, j int) bool {
		return len(sortedKeys[i]) > len(sortedKeys[j])
	})

	for _, ddMetric := range sortedKeys {
		promMetric := t.mapping[ddMetric]
		if strings.Contains(expr, ddMetric) {
			expr = strings.ReplaceAll(expr, ddMetric, promMetric)
		}
	}

	return expr
}

func (t *Transformer) translateAggregation(expr string) string {
	prefixes := map[string]string{
		"avg:":  "avg",
		"max:":  "max",
		"min:":  "min",
		"sum:":  "sum",
		"last:": "",
	}

	for prefix, funcName := range prefixes {
		if strings.HasPrefix(expr, prefix) {
			expr = strings.TrimPrefix(expr, prefix)
			if funcName != "" {
				expr = funcName + "(" + expr + ")"
			}
			break
		}
	}

	return expr
}

func (t *Transformer) translateTimeFunctions(expr string) string {
	rollupRegex := regexp.MustCompile(`\.rollup\((\w+)\)`)
	expr = rollupRegex.ReplaceAllStringFunc(expr, func(match string) string {
		submatches := rollupRegex.FindStringSubmatch(match)
		if len(submatches) > 1 {
			return "[" + submatches[1] + "]"
		}
		return "[1m]"
	})

	if strings.Contains(expr, ".as_count()") {
		expr = strings.ReplaceAll(expr, ".as_count()", "")
		if !strings.HasPrefix(expr, "increase(") {
			expr = "increase(" + expr + "[1m])"
		}
	}

	return expr
}

func (t *Transformer) translateTags(expr string) string {
	tagRegex := regexp.MustCompile(`\{([^}]+)\}`)
	return tagRegex.ReplaceAllStringFunc(expr, func(match string) string {
		inner := strings.Trim(match, "{}")
		parts := strings.Split(inner, ",")
		var labels []string
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if idx := strings.Index(part, ":"); idx > 0 {
				key := strings.TrimSpace(part[:idx])
				value := strings.TrimSpace(part[idx+1:])
				labels = append(labels, key+"=\""+value+"\"")
			} else {
				labels = append(labels, part)
			}
		}
		return "{" + strings.Join(labels, ", ") + "}"
	})
}
