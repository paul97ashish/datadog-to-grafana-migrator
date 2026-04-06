package audit

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type AuditLogger struct {
	warnings []Warning
}

type Warning struct {
	Severity string
	Message  string
	WidgetID int
}

func New() *AuditLogger {
	return &AuditLogger{}
}

func (a *AuditLogger) AddWarning(severity, message string, widgetID int) {
	a.warnings = append(a.warnings, Warning{
		Severity: severity,
		Message:  message,
		WidgetID: widgetID,
	})
}

func (a *AuditLogger) GetWarnings() []Warning {
	return a.warnings
}

func (a *AuditLogger) WarningCount() int {
	return len(a.warnings)
}

func (a *AuditLogger) GenerateHTMLReport(outputPath string) error {
	var sb strings.Builder

	sb.WriteString("<!DOCTYPE html>\n<html>\n<head>\n")
	sb.WriteString("<title>Migration Debt Report</title>\n")
	sb.WriteString("<style>\n")
	sb.WriteString("body { font-family: Arial, sans-serif; margin: 20px; }\n")
	sb.WriteString("table { border-collapse: collapse; width: 100%; }\n")
	sb.WriteString("th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }\n")
	sb.WriteString("th { background-color: #4CAF50; color: white; }\n")
	sb.WriteString(".error { background-color: #f8d7da; }\n")
	sb.WriteString(".warning { background-color: #fff3cd; }\n")
	sb.WriteString(".info { background-color: #d1ecf1; }\n")
	sb.WriteString("</style>\n</head>\n<body>\n")

	sb.WriteString(fmt.Sprintf("<h1>Migration Debt Report</h1>\n"))
	sb.WriteString(fmt.Sprintf("<p>Generated: %s</p>\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("<p>Total Issues: %d</p>\n", len(a.warnings)))

	unsupportedCount := 0
	errorCount := 0
	for _, w := range a.warnings {
		if w.Severity == "unsupported" {
			unsupportedCount++
		}
		if w.Severity == "error" {
			errorCount++
		}
	}

	sb.WriteString(fmt.Sprintf("<p>Unsupported Features: %d</p>\n", unsupportedCount))
	sb.WriteString(fmt.Sprintf("<p>Errors: %d</p>\n", errorCount))

	sb.WriteString("<h2>Details</h2>\n")
	sb.WriteString("<table>\n<tr><th>Severity</th><th>Widget ID</th><th>Message</th><th>Suggestion</th></tr>\n")

	for _, w := range a.warnings {
		rowClass := w.Severity
		suggestion := getSuggestion(w.Message)
		sb.WriteString(fmt.Sprintf("<tr class=\"%s\">\n", rowClass))
		sb.WriteString(fmt.Sprintf("<td>%s</td>\n", w.Severity))
		sb.WriteString(fmt.Sprintf("<td>%d</td>\n", w.WidgetID))
		sb.WriteString(fmt.Sprintf("<td>%s</td>\n", w.Message))
		sb.WriteString(fmt.Sprintf("<td>%s</td>\n", suggestion))
		sb.WriteString("</tr>\n")
	}

	sb.WriteString("</table>\n</body>\n</html>")

	return os.WriteFile(outputPath, []byte(sb.String()), 0644)
}

func (a *AuditLogger) GenerateTextReport(outputPath string) error {
	var sb strings.Builder

	sb.WriteString("Migration Debt Report\n")
	sb.WriteString("=====================\n")
	sb.WriteString(fmt.Sprintf("Generated: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("Total Issues: %d\n\n", len(a.warnings)))

	for _, w := range a.warnings {
		sb.WriteString(fmt.Sprintf("[%s] Widget %d: %s\n", w.Severity, w.WidgetID, w.Message))
		sb.WriteString(fmt.Sprintf("  Suggestion: %s\n\n", getSuggestion(w.Message)))
	}

	return os.WriteFile(outputPath, []byte(sb.String()), 0644)
}

func getSuggestion(message string) string {
	messageLower := strings.ToLower(message)
	if strings.Contains(messageLower, "anomalous") || strings.Contains(messageLower, "anomaly") {
		return "Use Prometheus recording rules with statistical outlier detection, or implement custom alerting logic."
	}
	if strings.Contains(messageLower, "watchdog") {
		return "Set up Grafana alerting rules with appropriate thresholds and notification channels."
	}
	if strings.Contains(messageLower, "forecast") || strings.Contains(messageLower, "predict") {
		return "Use Prometheus predict_linear() function or implement custom forecasting with recording rules."
	}
	if strings.Contains(messageLower, "unsupported") {
		return "Review the Datadog widget and recreate manually in Grafana using equivalent panels and queries."
	}
	return "Manual intervention required. Review the original Datadog widget and recreate in Grafana."
}
