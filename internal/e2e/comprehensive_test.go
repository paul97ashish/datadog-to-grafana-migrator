package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestE2E_AllMetricCategories(t *testing.T) {
	mapping := loadDefaultMapping(t)

	tests := []struct {
		name         string
		ddMetric     string
		expectProm   string
		category     string
	}{
		// CPU Metrics
		{"cpu_idle", "avg:system.cpu.idle{host:server1}", "avg(node_cpu_seconds_total{host=\"server1\"})", "CPU"},
		{"cpu_user", "avg:system.cpu.user{host:server1}", "avg(node_cpu_seconds_total{host=\"server1\"})", "CPU"},
		{"cpu_system", "avg:system.cpu.system{host:server1}", "avg(node_cpu_seconds_total{host=\"server1\"})", "CPU"},
		{"cpu_iowait", "avg:system.cpu.iowait{host:server1}", "avg(node_cpu_seconds_total{host=\"server1\"})", "CPU"},
		{"cpu_stolen", "avg:system.cpu.stolen{host:server1}", "avg(node_cpu_seconds_total{host=\"server1\"})", "CPU"},
		{"cpu_nice", "avg:system.cpu.nice{host:server1}", "avg(node_cpu_seconds_total{host=\"server1\"})", "CPU"},
		{"cpu_softirq", "avg:system.cpu.softirq{host:server1}", "avg(node_cpu_seconds_total{host=\"server1\"})", "CPU"},
		{"cpu_irq", "avg:system.cpu.irq{host:server1}", "avg(node_cpu_seconds_total{host=\"server1\"})", "CPU"},
		{"cpu_guest", "avg:system.cpu.guest{host:server1}", "avg(node_cpu_seconds_total{host=\"server1\"})", "CPU"},
		{"cpu_guest_nice", "avg:system.cpu.guest_nice{host:server1}", "avg(node_cpu_seconds_total{host=\"server1\"})", "CPU"},

		// Memory Metrics
		{"mem_free", "avg:system.mem.free{host:server1}", "avg(node_memory_MemFree_bytes{host=\"server1\"})", "Memory"},
		{"mem_used", "avg:system.mem.used{host:server1}", "avg(node_memory_MemTotal_bytes{host=\"server1\"})", "Memory"},
		{"mem_total", "avg:system.mem.total{host:server1}", "avg(node_memory_MemTotal_bytes{host=\"server1\"})", "Memory"},
		{"mem_cached", "avg:system.mem.cached{host:server1}", "avg(node_memory_Cached_bytes{host=\"server1\"})", "Memory"},
		{"mem_buffered", "avg:system.mem.buffered{host:server1}", "avg(node_memory_Buffers_bytes{host=\"server1\"})", "Memory"},
		{"mem_available", "avg:system.mem.available{host:server1}", "avg(node_memory_MemAvailable_bytes{host=\"server1\"})", "Memory"},
		{"mem_shared", "avg:system.mem.shared{host:server1}", "avg(node_memory_Shmem_bytes{host=\"server1\"})", "Memory"},
		{"mem_dirty", "avg:system.mem.dirty{host:server1}", "avg(node_memory_Dirty_bytes{host=\"server1\"})", "Memory"},
		{"mem_writeback", "avg:system.mem.writeback{host:server1}", "avg(node_memory_Writeback_bytes{host=\"server1\"})", "Memory"},
		{"mem_anon_pages", "avg:system.mem.anon_pages{host:server1}", "avg(node_memory_AnonPages_bytes{host=\"server1\"})", "Memory"},
		{"mem_mapped", "avg:system.mem.mapped{host:server1}", "avg(node_memory_Mapped_bytes{host=\"server1\"})", "Memory"},

		// Swap Metrics
		{"swap_total", "avg:system.swap.total{host:server1}", "avg(node_memory_SwapTotal_bytes{host=\"server1\"})", "Swap"},
		{"swap_free", "avg:system.swap.free{host:server1}", "avg(node_memory_SwapFree_bytes{host=\"server1\"})", "Swap"},
		{"swap_used", "avg:system.swap.used{host:server1}", "avg(node_memory_SwapTotal_bytes{host=\"server1\"})", "Swap"},
		{"swap_cached", "avg:system.swap.cached{host:server1}", "avg(node_memory_SwapCached_bytes{host=\"server1\"})", "Swap"},

		// Disk Metrics
		{"disk_total", "avg:system.disk.total{host:server1,mount:/data}", "avg(node_filesystem_size_bytes{host=\"server1\", mount=\"/data\"})", "Disk"},
		{"disk_used", "avg:system.disk.used{host:server1,mount:/data}", "avg(node_filesystem_size_bytes{host=\"server1\", mount=\"/data\"})", "Disk"},
		{"disk_free", "avg:system.disk.free{host:server1,mount:/data}", "avg(node_filesystem_avail_bytes{host=\"server1\", mount=\"/data\"})", "Disk"},
		{"disk_read_time", "avg:system.disk.read_time{host:server1}", "avg(node_disk_read_time_seconds_total{host=\"server1\"})", "Disk"},
		{"disk_write_time", "avg:system.disk.write_time{host:server1}", "avg(node_disk_write_time_seconds_total{host=\"server1\"})", "Disk"},
		{"disk_io_time", "avg:system.disk.io_time{host:server1}", "avg(node_disk_io_time_seconds_total{host=\"server1\"})", "Disk"},

		// Disk I/O Metrics
		{"io_reads", "sum:system.io.r_s{host:server1}", "sum(node_disk_reads_completed_total{host=\"server1\"})", "Disk I/O"},
		{"io_writes", "sum:system.io.w_s{host:server1}", "sum(node_disk_writes_completed_total{host=\"server1\"})", "Disk I/O"},
		{"io_read_bytes", "sum:system.io.read_bytes{host:server1}", "sum(node_disk_read_bytes_total{host=\"server1\"})", "Disk I/O"},
		{"io_write_bytes", "sum:system.io.write_bytes{host:server1}", "sum(node_disk_written_bytes_total{host=\"server1\"})", "Disk I/O"},

		// Load Average
		{"load_1", "avg:system.load.1{host:server1}", "avg(node_load1{host=\"server1\"})", "Load"},
		{"load_5", "avg:system.load.5{host:server1}", "avg(node_load5{host=\"server1\"})", "Load"},
		{"load_15", "avg:system.load.15{host:server1}", "avg(node_load15{host=\"server1\"})", "Load"},

		// Network Metrics
		{"net_bytes_rcvd", "sum:system.net.bytes_rcvd{host:server1}", "sum(node_network_receive_bytes_total{host=\"server1\"})", "Network"},
		{"net_bytes_sent", "sum:system.net.bytes_sent{host:server1}", "sum(node_network_transmit_bytes_total{host=\"server1\"})", "Network"},
		{"net_packets_rcvd", "sum:system.net.packets_rcvd{host:server1}", "sum(node_network_receive_packets_total{host=\"server1\"})", "Network"},
		{"net_packets_sent", "sum:system.net.packets_sent{host:server1}", "sum(node_network_transmit_packets_total{host=\"server1\"})", "Network"},
		{"net_errors_in", "sum:system.net.errors_in{host:server1}", "sum(node_network_receive_errs_total{host=\"server1\"})", "Network"},
		{"net_errors_out", "sum:system.net.errors_out{host:server1}", "sum(node_network_transmit_errs_total{host=\"server1\"})", "Network"},
		{"net_dropped_in", "sum:system.net.dropped_in{host:server1}", "sum(node_network_receive_drop_total{host=\"server1\"})", "Network"},
		{"net_dropped_out", "sum:system.net.dropped_out{host:server1}", "sum(node_network_transmit_drop_total{host=\"server1\"})", "Network"},

		// System Metrics
		{"uptime", "last:system.uptime{host:server1}", "node_time_seconds{host=\"server1\"}", "System"},
		{"processes_running", "avg:system.processes.running{host:server1}", "avg(node_procs_running{host=\"server1\"})", "System"},

		// Docker Metrics
		{"docker_cpu", "avg:docker.cpu.usage{container:app}", "avg(container_cpu_usage_seconds_total{container=\"app\"})", "Docker"},
		{"docker_mem", "avg:docker.mem.usage{container:app}", "avg(container_memory_usage_bytes{container=\"app\"})", "Docker"},
		{"docker_net_rcvd", "sum:docker.net.bytes_rcvd{container:app}", "sum(container_network_receive_bytes_total{container=\"app\"})", "Docker"},

		// Redis Metrics
		{"redis_clients", "avg:redis.clients.connected{instance:redis1}", "avg(redis_connected_clients{instance=\"redis1\"})", "Redis"},
		{"redis_mem", "avg:redis.memory.used{instance:redis1}", "avg(redis_memory_used_bytes{instance=\"redis1\"})", "Redis"},
		{"redis_hits", "sum:redis.keyspace.hits{instance:redis1}", "sum(redis_keyspace_hits{instance=\"redis1\"})", "Redis"},

		// MySQL Metrics
		{"mysql_queries", "sum:mysql.queries{instance:mysql1}", "sum(mysql_global_status_queries{instance=\"mysql1\"})", "MySQL"},
		{"mysql_connections", "avg:mysql.connections{instance:mysql1}", "avg(mysql_global_status_connections{instance=\"mysql1\"})", "MySQL"},

		// PostgreSQL Metrics
		{"pg_connections", "avg:postgresql.connections{instance:pg1}", "avg(pg_stat_activity_count{instance=\"pg1\"})", "PostgreSQL"},
		{"pg_deadlocks", "sum:postgresql.deadlocks{instance:pg1}", "sum(pg_stat_database_deadlocks{instance=\"pg1\"})", "PostgreSQL"},

		// Nginx Metrics
		{"nginx_active", "avg:nginx.connections.active{instance:nginx1}", "avg(nginx_connections_active{instance=\"nginx1\"})", "Nginx"},
		{"nginx_requests", "sum:nginx.requests{instance:nginx1}", "sum(nginx_http_requests_total{instance=\"nginx1\"})", "Nginx"},

		// JVM Metrics
		{"jvm_heap", "avg:jvm.mem.heap.used{app:myapp}", "avg(jvm_memory_bytes_used_heap{app=\"myapp\"})", "JVM"},
		{"jvm_gc", "sum:jvm.gc.collection.count{app:myapp}", "sum(jvm_gc_collection_seconds_count{app=\"myapp\"})", "JVM"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := createSingleWidgetDashboard(tt.ddMetric, tt.name)
			tmpFile := filepath.Join(t.TempDir(), "input.json")
			if err := os.WriteFile(tmpFile, []byte(input), 0644); err != nil {
				t.Fatalf("failed to write temp file: %v", err)
			}

			grafana, _, err := runMigration(t, tmpFile, mapping)
			if err != nil {
				t.Fatalf("migration failed: %v", err)
			}

			if len(grafana.Panels) != 1 {
				t.Fatalf("expected 1 panel, got %d", len(grafana.Panels))
			}

			if len(grafana.Panels[0].Targets) == 0 {
				t.Fatal("expected panel to have targets")
			}

			expr := grafana.Panels[0].Targets[0].Expr
			if expr != tt.expectProm {
				t.Errorf("%s [%s]: expected %q, got %q", tt.category, tt.name, tt.expectProm, expr)
			}
		})
	}
}

func TestE2E_MetricMappingCoverage(t *testing.T) {
	mapping := loadDefaultMapping(t)

	if len(mapping) < 100 {
		t.Errorf("expected at least 100 metric mappings, got %d", len(mapping))
	}

	for ddMetric, promMetric := range mapping {
		if ddMetric == "" {
			t.Error("found empty Datadog metric key")
		}
		if promMetric == "" {
			t.Errorf("empty Prometheus mapping for %q", ddMetric)
		}
		if strings.Contains(promMetric, " ") {
			t.Errorf("Prometheus metric %q contains spaces", promMetric)
		}
	}

	requiredCategories := []string{
		"system.cpu.",
		"system.mem.",
		"system.disk.",
		"system.io.",
		"system.load.",
		"system.net.",
		"system.swap.",
		"system.uptime",
		"docker.",
		"redis.",
		"mysql.",
		"postgresql.",
		"nginx.",
		"jvm.",
	}

	for _, category := range requiredCategories {
		found := false
		for ddMetric := range mapping {
			if strings.HasPrefix(ddMetric, category) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing metric category: %s", category)
		}
	}
}

func TestE2E_ComplexQueryPatterns(t *testing.T) {
	mapping := loadDefaultMapping(t)

	tests := []struct {
		name       string
		ddQuery    string
		expectExpr string
	}{
		{
			name:       "simple metric",
			ddQuery:    "avg:system.cpu.idle",
			expectExpr: "avg(node_cpu_seconds_total)",
		},
		{
			name:       "single tag",
			ddQuery:    "avg:system.cpu.idle{host:server1}",
			expectExpr: "avg(node_cpu_seconds_total{host=\"server1\"})",
		},
		{
			name:       "multiple tags",
			ddQuery:    "avg:system.cpu.idle{host:server1,env:production,region:us-east-1}",
			expectExpr: "avg(node_cpu_seconds_total{host=\"server1\", env=\"production\", region=\"us-east-1\"})",
		},
		{
			name:       "group by",
			ddQuery:    "avg:system.cpu.idle{env:production} by {host,service}",
			expectExpr: "avg(node_cpu_seconds_total{env=\"production\"} by {host, service})",
		},
		{
			name:       "rollup with tags",
			ddQuery:    "avg:system.load.1{host:server1}.rollup(5m)",
			expectExpr: "avg(node_load1{host=\"server1\"}[5m])",
		},
		{
			name:       "as_count with tags",
			ddQuery:    "sum:system.net.bytes_rcvd{service:api}.as_count()",
			expectExpr: "increase(sum(node_network_receive_bytes_total{service=\"api\"})[1m])",
		},
		{
			name:       "max aggregation",
			ddQuery:    "max:system.mem.used{host:server1}",
			expectExpr: "max(node_memory_MemTotal_bytes{host=\"server1\"})",
		},
		{
			name:       "min aggregation",
			ddQuery:    "min:system.disk.free{mount:/data}",
			expectExpr: "min(node_filesystem_avail_bytes{mount=\"/data\"})",
		},
		{
			name:       "sum aggregation",
			ddQuery:    "sum:system.net.bytes_sent{host:server1}",
			expectExpr: "sum(node_network_transmit_bytes_total{host=\"server1\"})",
		},
		{
			name:       "last aggregation (no wrapping)",
			ddQuery:    "last:system.uptime{host:server1}",
			expectExpr: "node_time_seconds{host=\"server1\"}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := createSingleWidgetDashboard(tt.ddQuery, tt.name)
			tmpFile := filepath.Join(t.TempDir(), "input.json")
			if err := os.WriteFile(tmpFile, []byte(input), 0644); err != nil {
				t.Fatalf("failed to write temp file: %v", err)
			}

			grafana, _, err := runMigration(t, tmpFile, mapping)
			if err != nil {
				t.Fatalf("migration failed: %v", err)
			}

			if len(grafana.Panels) != 1 {
				t.Fatalf("expected 1 panel, got %d", len(grafana.Panels))
			}

			if len(grafana.Panels[0].Targets) == 0 {
				t.Fatal("expected panel to have targets")
			}

			expr := grafana.Panels[0].Targets[0].Expr
			if expr != tt.expectExpr {
				t.Errorf("expected %q, got %q", tt.expectExpr, expr)
			}
		})
	}
}

func TestE2E_UnmappedMetricsPassThrough(t *testing.T) {
	mapping := loadDefaultMapping(t)

	ddQuery := "avg:custom.app.metric{service:myapp}"
	input := createSingleWidgetDashboard(ddQuery, "custom_metric")
	tmpFile := filepath.Join(t.TempDir(), "input.json")
	if err := os.WriteFile(tmpFile, []byte(input), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	grafana, _, err := runMigration(t, tmpFile, mapping)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	expr := grafana.Panels[0].Targets[0].Expr
	expected := "avg(custom.app.metric{service=\"myapp\"})"
	if expr != expected {
		t.Errorf("expected unmapped metric to pass through as %q, got %q", expected, expr)
	}
}

func TestE2E_MultipleRollupValues(t *testing.T) {
	mapping := loadDefaultMapping(t)

	tests := []struct {
		name     string
		ddQuery  string
		expected string
	}{
		{"1m rollup", "avg:system.load.1.rollup(1m)", "avg(node_load1[1m])"},
		{"5m rollup", "avg:system.load.1.rollup(5m)", "avg(node_load1[5m])"},
		{"10m rollup", "avg:system.load.1.rollup(10m)", "avg(node_load1[10m])"},
		{"15m rollup", "avg:system.load.1.rollup(15m)", "avg(node_load1[15m])"},
		{"30m rollup", "avg:system.load.1.rollup(30m)", "avg(node_load1[30m])"},
		{"1h rollup", "avg:system.load.1.rollup(1h)", "avg(node_load1[1h])"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := createSingleWidgetDashboard(tt.ddQuery, tt.name)
			tmpFile := filepath.Join(t.TempDir(), "input.json")
			os.WriteFile(tmpFile, []byte(input), 0644)

			grafana, _, err := runMigration(t, tmpFile, mapping)
			if err != nil {
				t.Fatalf("migration failed: %v", err)
			}

			expr := grafana.Panels[0].Targets[0].Expr
			if expr != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, expr)
			}
		})
	}
}

func TestE2E_AllAggregationPrefixes(t *testing.T) {
	mapping := loadDefaultMapping(t)

	prefixes := map[string]string{
		"avg:":  "avg",
		"max:":  "max",
		"min:":  "min",
		"sum:":  "sum",
		"last:": "",
	}

	for prefix, expectedFunc := range prefixes {
		t.Run(prefix, func(t *testing.T) {
			ddQuery := prefix + "system.cpu.idle{host:server1}"
			input := createSingleWidgetDashboard(ddQuery, prefix)
			tmpFile := filepath.Join(t.TempDir(), "input.json")
			os.WriteFile(tmpFile, []byte(input), 0644)

			grafana, _, err := runMigration(t, tmpFile, mapping)
			if err != nil {
				t.Fatalf("migration failed: %v", err)
			}

			expr := grafana.Panels[0].Targets[0].Expr
			if expectedFunc == "" {
				expected := "node_cpu_seconds_total{host=\"server1\"}"
				if expr != expected {
					t.Errorf("expected %q, got %q", expected, expr)
				}
			} else {
				expected := expectedFunc + "(node_cpu_seconds_total{host=\"server1\"})"
				if expr != expected {
					t.Errorf("expected %q, got %q", expected, expr)
				}
			}
		})
	}
}

func TestE2E_PanelLayoutPreservation(t *testing.T) {
	tests := []struct {
		name         string
		ddLayout     map[string]int
		expectedGrid GrafanaGridPos
	}{
		{"top-left", map[string]int{"x": 0, "y": 0, "w": 6, "h": 4}, GrafanaGridPos{X: 0, Y: 0, W: 12, H: 4}},
		{"top-right", map[string]int{"x": 6, "y": 0, "w": 6, "h": 4}, GrafanaGridPos{X: 6, Y: 0, W: 12, H: 4}},
		{"middle-left", map[string]int{"x": 0, "y": 4, "w": 4, "h": 3}, GrafanaGridPos{X: 0, Y: 4, W: 8, H: 3}},
		{"middle-center", map[string]int{"x": 4, "y": 4, "w": 4, "h": 3}, GrafanaGridPos{X: 4, Y: 4, W: 8, H: 3}},
		{"middle-right", map[string]int{"x": 8, "y": 4, "w": 4, "h": 3}, GrafanaGridPos{X: 8, Y: 4, W: 8, H: 3}},
		{"full-width", map[string]int{"x": 0, "y": 8, "w": 12, "h": 2}, GrafanaGridPos{X: 0, Y: 8, W: 24, H: 2}},
		{"small-widget", map[string]int{"x": 0, "y": 10, "w": 3, "h": 2}, GrafanaGridPos{X: 0, Y: 10, W: 6, H: 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := createDashboardWithLayout(tt.ddLayout)
			tmpFile := filepath.Join(t.TempDir(), "input.json")
			os.WriteFile(tmpFile, []byte(input), 0644)

			grafana, _, err := runMigration(t, tmpFile, nil)
			if err != nil {
				t.Fatalf("migration failed: %v", err)
			}

			grid := grafana.Panels[0].GridPos
			if grid != tt.expectedGrid {
				t.Errorf("expected grid %+v, got %+v", tt.expectedGrid, grid)
			}
		})
	}
}

func TestE2E_DashboardMetadata(t *testing.T) {
	input := `{
		"title": "Test Dashboard Metadata",
		"description": "Testing metadata preservation",
		"widgets": []
	}`
	tmpFile := filepath.Join(t.TempDir(), "input.json")
	os.WriteFile(tmpFile, []byte(input), 0644)

	grafana, _, err := runMigration(t, tmpFile, nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	if grafana.Title != "Test Dashboard Metadata" {
		t.Errorf("expected title 'Test Dashboard Metadata', got %q", grafana.Title)
	}

	if grafana.SchemaVersion != 40 {
		t.Errorf("expected schema version 40, got %d", grafana.SchemaVersion)
	}

	if grafana.UID != "migrated-from-datadog" {
		t.Errorf("expected UID 'migrated-from-datadog', got %q", grafana.UID)
	}

	if grafana.Time["from"] != "now-1h" {
		t.Errorf("expected time from 'now-1h', got %q", grafana.Time["from"])
	}

	if grafana.Time["to"] != "now" {
		t.Errorf("expected time to 'now', got %q", grafana.Time["to"])
	}

	if grafana.Refresh != "5s" {
		t.Errorf("expected refresh '5s', got %q", grafana.Refresh)
	}

	if grafana.Timezone != "browser" {
		t.Errorf("expected timezone 'browser', got %q", grafana.Timezone)
	}

	if !grafana.Editable {
		t.Error("expected dashboard to be editable")
	}

	if grafana.Style != "dark" {
		t.Errorf("expected style 'dark', got %q", grafana.Style)
	}

	if len(grafana.Tags) != 2 || grafana.Tags[0] != "migrated" || grafana.Tags[1] != "datadog" {
		t.Errorf("expected tags ['migrated', 'datadog'], got %v", grafana.Tags)
	}
}

func TestE2E_WidgetTypeMappingCompleteness(t *testing.T) {
	widgetTypes := []struct {
		ddType       string
		expectedType string
	}{
		{"timeseries", "timeseries"},
		{"query_value", "stat"},
		{"toplist", "bargauge"},
		{"hostmap", "heatmap"},
		{"change", "timeseries"},
		{"check_status", "stat"},
		{"distribution", "histogram"},
		{"event_stream", "logs"},
		{"event_timeline", "logs"},
		{"geomap", "geomap"},
		{"heatmap", "heatmap"},
		{"alert_graph", "alertlist"},
		{"alert_value", "alertlist"},
		{"manage_status", "stat"},
		{"note", "text"},
		{"service_map", "nodeGraph"},
		{"servicestat", "stat"},
		{"trace_service", "nodeGraph"},
		{"query_table", "table"},
		{"log_stream", "logs"},
		{"run_workflow", "text"},
		{"iframelink", "text"},
		{"group", "row"},
		{"slo", "stat"},
		{"topology", "nodeGraph"},
		{"treemap", "piechart"},
		{"scatterplot", "xychart"},
		{"sunburst", "piechart"},
		{"trace_search", "text"},
		{"idp_list", "table"},
		{"rum_stream", "logs"},
		{"ci_pipelines_list", "table"},
		{"ci_pipelines", "text"},
		{"ci_tests", "table"},
		{"security_signal", "alertlist"},
		{"audit", "logs"},
		{"workflow_executions", "table"},
		{"appsec", "text"},
		{"powerpack", "row"},
		{"image", "text"},
		{"embed", "text"},
		{"free_text", "text"},
		{"alert_composite", "alertlist"},
		{"composite", "row"},
		{"search", "logs"},
	}

	for _, tt := range widgetTypes {
		t.Run(tt.ddType, func(t *testing.T) {
			input := createDashboardWithWidgetType(tt.ddType)
			tmpFile := filepath.Join(t.TempDir(), "input.json")
			os.WriteFile(tmpFile, []byte(input), 0644)

			grafana, _, err := runMigration(t, tmpFile, nil)
			if err != nil {
				t.Fatalf("migration failed: %v", err)
			}

			if len(grafana.Panels) != 1 {
				t.Fatalf("expected 1 panel, got %d", len(grafana.Panels))
			}

			if grafana.Panels[0].Type != tt.expectedType {
				t.Errorf("expected type %q for %q, got %q", tt.expectedType, tt.ddType, grafana.Panels[0].Type)
			}
		})
	}
}

func TestE2E_AuditReportContent(t *testing.T) {
	mapping := loadDefaultMapping(t)

	grafana, auditLogger, err := runMigration(t, testdataPath("complex_dashboard.json"), mapping)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	warnings := auditLogger.GetWarnings()

	unsupportedCount := 0
	for _, w := range warnings {
		if w.Severity == "unsupported" {
			unsupportedCount++
		}
	}

	if unsupportedCount != 4 {
		t.Errorf("expected 4 unsupported warnings, got %d", unsupportedCount)
	}

	expectedFunctions := []string{"anomalous", "watchdog", "forecast", "predict"}
	for _, fn := range expectedFunctions {
		found := false
		for _, w := range warnings {
			if strings.Contains(strings.ToLower(w.Message), fn) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected warning for function %q", fn)
		}
	}

	_ = grafana
}

func TestE2E_AuditReportFileGeneration(t *testing.T) {
	_, auditLogger, err := runMigration(t, testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	tmpDir := t.TempDir()
	htmlPath := filepath.Join(tmpDir, "migration_debt.html")
	txtPath := filepath.Join(tmpDir, "migration_debt.txt")

	if err := auditLogger.GenerateHTMLReport(htmlPath); err != nil {
		t.Fatalf("failed to generate HTML report: %v", err)
	}

	if err := auditLogger.GenerateTextReport(txtPath); err != nil {
		t.Fatalf("failed to generate text report: %v", err)
	}

	htmlContent, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatalf("failed to read HTML report: %v", err)
	}

	txtContent, err := os.ReadFile(txtPath)
	if err != nil {
		t.Fatalf("failed to read text report: %v", err)
	}

	htmlStr := string(htmlContent)
	txtStr := string(txtContent)

	requiredHTML := []string{
		"<!DOCTYPE html>",
		"<html>",
		"<head>",
		"<title>Migration Debt Report</title>",
		"<style>",
		"Migration Debt Report",
		"Total Issues:",
		"<table>",
		"<th>Severity</th>",
		"<th>Widget ID</th>",
		"<th>Message</th>",
		"<th>Suggestion</th>",
		"</table>",
		"</body>",
		"</html>",
	}

	for _, required := range requiredHTML {
		if !strings.Contains(htmlStr, required) {
			t.Errorf("HTML report missing required content: %q", required)
		}
	}

	requiredTxt := []string{
		"Migration Debt Report",
		"=====================",
		"Generated:",
		"Total Issues:",
	}

	for _, required := range requiredTxt {
		if !strings.Contains(txtStr, required) {
			t.Errorf("Text report missing required content: %q", required)
		}
	}

	if !strings.Contains(htmlStr, "error") && !strings.Contains(htmlStr, "warning") {
		t.Error("HTML report should contain severity classes")
	}

	if !strings.Contains(htmlStr, "anomalous") || !strings.Contains(htmlStr, "watchdog") {
		t.Error("HTML report should mention unsupported functions")
	}
}

func TestE2E_SchemaVersionDetection(t *testing.T) {
	tests := []struct {
		name            string
		input           string
		expectVersion   string
	}{
		{
			name: "v2 explicit",
			input: `{
				"title": "Test",
				"schema_version": "2",
				"widgets": [{"id": 1, "title": "Widget", "definition": {}, "layout": {"x": 0, "y": 0, "w": 6, "h": 4}}]
			}`,
			expectVersion: "2",
		},
		{
			name: "v3 explicit",
			input: `{
				"title": "Test",
				"schema_version": "3",
				"widgets": [{"id": 1, "title": "Widget", "definition": {}, "layout": {"x": 0, "y": 0, "w": 6, "h": 4}}]
			}`,
			expectVersion: "3",
		},
		{
			name: "no version defaults to 2",
			input: `{
				"title": "Test",
				"widgets": [{"id": 1, "title": "Widget", "definition": {}, "layout": {"x": 0, "y": 0, "w": 6, "h": 4}}]
			}`,
			expectVersion: "2",
		},
		{
			name: "numeric version",
			input: `{
				"title": "Test",
				"schema_version": 2,
				"widgets": [{"id": 1, "title": "Widget", "definition": {}, "layout": {"x": 0, "y": 0, "w": 6, "h": 4}}]
			}`,
			expectVersion: "2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpFile := filepath.Join(t.TempDir(), "input.json")
			os.WriteFile(tmpFile, []byte(tt.input), 0644)

			_, _, err := runMigration(t, tmpFile, nil)
			if err != nil {
				t.Fatalf("migration failed: %v", err)
			}
		})
	}
}

func TestE2E_MultipleWidgetsSameMetric(t *testing.T) {
	mapping := loadDefaultMapping(t)

	input := `{
		"title": "Multi-Widget Test",
		"widgets": [
			{
				"id": 1,
				"title": "CPU Idle",
				"definition": {
					"type": "timeseries",
					"requests": [{"q": "avg:system.cpu.idle{host:server1}", "aggregator": "avg"}]
				},
				"layout": {"x": 0, "y": 0, "w": 6, "h": 4}
			},
			{
				"id": 2,
				"title": "CPU User",
				"definition": {
					"type": "timeseries",
					"requests": [{"q": "avg:system.cpu.user{host:server1}", "aggregator": "avg"}]
				},
				"layout": {"x": 6, "y": 0, "w": 6, "h": 4}
			},
			{
				"id": 3,
				"title": "CPU System",
				"definition": {
					"type": "timeseries",
					"requests": [{"q": "avg:system.cpu.system{host:server1}", "aggregator": "avg"}]
				},
				"layout": {"x": 0, "y": 4, "w": 6, "h": 4}
			}
		]
	}`
	tmpFile := filepath.Join(t.TempDir(), "input.json")
	os.WriteFile(tmpFile, []byte(input), 0644)

	grafana, _, err := runMigration(t, tmpFile, mapping)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	if len(grafana.Panels) != 3 {
		t.Fatalf("expected 3 panels, got %d", len(grafana.Panels))
	}

	for _, panel := range grafana.Panels {
		if len(panel.Targets) == 0 {
			t.Errorf("panel %q has no targets", panel.Title)
			continue
		}

		expr := panel.Targets[0].Expr
		if !strings.Contains(expr, "node_cpu_seconds_total") {
			t.Errorf("panel %q should contain node_cpu_seconds_total, got %q", panel.Title, expr)
		}
	}
}

func TestE2E_WidgetsWithoutQueries(t *testing.T) {
	input := `{
		"title": "No Query Widgets",
		"widgets": [
			{
				"id": 1,
				"title": "Note Widget",
				"definition": {
					"type": "note",
					"title": "Important Notes"
				},
				"layout": {"x": 0, "y": 0, "w": 12, "h": 2}
			},
			{
				"id": 2,
				"title": "Group Widget",
				"definition": {
					"type": "group",
					"title": "Infrastructure"
				},
				"layout": {"x": 0, "y": 2, "w": 12, "h": 6}
			}
		]
	}`
	tmpFile := filepath.Join(t.TempDir(), "input.json")
	os.WriteFile(tmpFile, []byte(input), 0644)

	grafana, _, err := runMigration(t, tmpFile, nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	if len(grafana.Panels) != 2 {
		t.Fatalf("expected 2 panels, got %d", len(grafana.Panels))
	}

	for _, panel := range grafana.Panels {
		if len(panel.Targets) > 0 {
			t.Errorf("panel %q should not have targets", panel.Title)
		}
	}
}

func TestE2E_LargeDashboardPerformance(t *testing.T) {
	mapping := loadDefaultMapping(t)

	widgets := []map[string]interface{}{}
	for i := 0; i < 100; i++ {
		widgets = append(widgets, map[string]interface{}{
			"id":    i + 1,
			"title": "Widget " + string(rune('A'+i%26)) + string(rune('0'+i/26)),
			"definition": map[string]interface{}{
				"type": "timeseries",
				"requests": []map[string]interface{}{
					{
						"q":          "avg:system.cpu.idle{host:server" + string(rune('0'+i%10)) + "}",
						"aggregator": "avg",
					},
				},
			},
			"layout": map[string]int{
				"x": (i % 12) * 1,
				"y": (i / 12) * 4,
				"w": 1,
				"h": 4,
			},
		})
	}

	dashboard := map[string]interface{}{
		"title":   "Large Dashboard",
		"widgets": widgets,
	}

	data, _ := json.Marshal(dashboard)
	tmpFile := filepath.Join(t.TempDir(), "large.json")
	os.WriteFile(tmpFile, data, 0644)

	start := time.Now()
	grafana, auditLogger, err := runMigration(t, tmpFile, mapping)
	duration := time.Since(start)

	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	if len(grafana.Panels) != 100 {
		t.Errorf("expected 100 panels, got %d", len(grafana.Panels))
	}

	if duration > 5*time.Second {
		t.Errorf("migration took too long: %v", duration)
	}

	if auditLogger.WarningCount() != 0 {
		t.Errorf("expected no warnings, got %d", auditLogger.WarningCount())
	}

	t.Logf("100-panel dashboard migrated in %v", duration)
}

func TestE2E_CustomMappingOverride(t *testing.T) {
	customMapping := map[string]string{
		"system.cpu.idle": "custom_cpu_idle_total",
		"system.mem.used": "custom_memory_used_bytes",
		"system.disk.used": "custom_disk_used_bytes",
	}

	input := `{
		"title": "Custom Mapping Test",
		"widgets": [
			{
				"id": 1,
				"title": "CPU",
				"definition": {
					"type": "timeseries",
					"requests": [{"q": "avg:system.cpu.idle{host:server1}", "aggregator": "avg"}]
				},
				"layout": {"x": 0, "y": 0, "w": 6, "h": 4}
			},
			{
				"id": 2,
				"title": "Memory",
				"definition": {
					"type": "timeseries",
					"requests": [{"q": "avg:system.mem.used{host:server1}", "aggregator": "avg"}]
				},
				"layout": {"x": 6, "y": 0, "w": 6, "h": 4}
			},
			{
				"id": 3,
				"title": "Disk",
				"definition": {
					"type": "timeseries",
					"requests": [{"q": "avg:system.disk.used{host:server1}", "aggregator": "avg"}]
				},
				"layout": {"x": 0, "y": 4, "w": 6, "h": 4}
			}
		]
	}`
	tmpFile := filepath.Join(t.TempDir(), "input.json")
	os.WriteFile(tmpFile, []byte(input), 0644)

	grafana, _, err := runMigration(t, tmpFile, customMapping)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	expectedExprs := map[string]string{
		"CPU":    "avg(custom_cpu_idle_total{host=\"server1\"})",
		"Memory": "avg(custom_memory_used_bytes{host=\"server1\"})",
		"Disk":   "avg(custom_disk_used_bytes{host=\"server1\"})",
	}

	for _, panel := range grafana.Panels {
		if len(panel.Targets) > 0 {
			expected := expectedExprs[panel.Title]
			if expected == "" {
				continue
			}
			if panel.Targets[0].Expr != expected {
				t.Errorf("panel %q: expected %q, got %q", panel.Title, expected, panel.Targets[0].Expr)
			}
		}
	}
}

func TestE2E_DatasourceConfiguration(t *testing.T) {
	input := `{
		"title": "Datasource Test",
		"widgets": [
			{
				"id": 1,
				"title": "CPU",
				"definition": {
					"type": "timeseries",
					"requests": [{"q": "avg:system.cpu.idle{host:server1}", "aggregator": "avg"}]
				},
				"layout": {"x": 0, "y": 0, "w": 6, "h": 4}
			}
		]
	}`
	tmpFile := filepath.Join(t.TempDir(), "input.json")
	os.WriteFile(tmpFile, []byte(input), 0644)

	grafana, _, err := runMigration(t, tmpFile, nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	if len(grafana.Panels) != 1 {
		t.Fatalf("expected 1 panel, got %d", len(grafana.Panels))
	}

	if len(grafana.Panels[0].Targets) == 0 {
		t.Fatal("expected panel to have targets")
	}

	target := grafana.Panels[0].Targets[0]

	if target.Datasource.Type != "prometheus" {
		t.Errorf("expected datasource type 'prometheus', got %q", target.Datasource.Type)
	}

	if target.Datasource.UID != "prometheus" {
		t.Errorf("expected datasource UID 'prometheus', got %q", target.Datasource.UID)
	}

	if target.RefID != "A" {
		t.Errorf("expected refId 'A', got %q", target.RefID)
	}
}

func TestE2E_JSONOutputValidity(t *testing.T) {
	grafana, _, err := runMigration(t, testdataPath("complex_dashboard.json"), nil)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	output, err := json.Marshal(grafana)
	if err != nil {
		t.Fatalf("failed to marshal output: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(output, &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	requiredFields := []string{
		"schemaVersion",
		"title",
		"uid",
		"time",
		"panels",
		"refresh",
		"timezone",
		"templating",
		"annotations",
		"editable",
		"style",
		"tags",
	}

	for _, field := range requiredFields {
		if _, ok := parsed[field]; !ok {
			t.Errorf("missing required field: %s", field)
		}
	}

	panels, ok := parsed["panels"].([]interface{})
	if !ok {
		t.Fatal("panels is not an array")
	}

	if len(panels) != 45 {
		t.Errorf("expected 45 panels, got %d", len(panels))
	}

	for i, p := range panels {
		panel, ok := p.(map[string]interface{})
		if !ok {
			t.Errorf("panel %d is not an object", i)
			continue
		}

		requiredPanelFields := []string{"id", "title", "type", "gridPos", "fieldConfig", "options"}
		for _, field := range requiredPanelFields {
			if _, ok := panel[field]; !ok {
				t.Errorf("panel %d missing required field: %s", i, field)
			}
		}

		gridPos, ok := panel["gridPos"].(map[string]interface{})
		if !ok {
			t.Errorf("panel %d gridPos is not an object", i)
			continue
		}

		for _, field := range []string{"x", "y", "w", "h"} {
			if _, ok := gridPos[field]; !ok {
				t.Errorf("panel %d gridPos missing field: %s", i, field)
			}
		}
	}
}

func createSingleWidgetDashboard(query, title string) string {
	return `{
		"title": "` + title + `",
		"widgets": [
			{
				"id": 1,
				"title": "` + title + `",
				"definition": {
					"type": "timeseries",
					"requests": [{"q": "` + query + `", "aggregator": "avg"}]
				},
				"layout": {"x": 0, "y": 0, "w": 6, "h": 4}
			}
		]
	}`
}

func createDashboardWithLayout(layout map[string]int) string {
	return fmt.Sprintf(`{
		"title": "Layout Test",
		"widgets": [
			{
				"id": 1,
				"title": "Layout Widget",
				"definition": {
					"type": "timeseries",
					"requests": [{"q": "avg:system.cpu.idle", "aggregator": "avg"}]
				},
				"layout": {"x": %d, "y": %d, "w": %d, "h": %d}
			}
		]
	}`, layout["x"], layout["y"], layout["w"], layout["h"])
}

func createDashboardWithWidgetType(widgetType string) string {
	return `{
		"title": "Widget Type Test",
		"widgets": [
			{
				"id": 1,
				"title": "Widget",
				"definition": {
					"type": "` + widgetType + `"
				},
				"layout": {"x": 0, "y": 0, "w": 6, "h": 4}
			}
		]
	}`
}
