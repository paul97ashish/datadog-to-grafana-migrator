# The Observability Porter

> **A high-performance, deterministic compiler for migrating Datadog dashboards to Grafana.**

No AI. No cloud API. No surprises. Your infrastructure metadata never leaves your machine.

---

## What Is This?

The Observability Porter is a **command-line tool** that takes a Datadog dashboard JSON file as input and produces a fully functional Grafana dashboard JSON file as output. It works like a traditional compiler:

```
Datadog JSON  →  Parser  →  IR  →  Transformer  →  Serializer  →  Grafana JSON
```

This means every translation step is **deterministic** — the same input always produces the same output. There are no AI hallucinations, no unpredictable behavior, and no data sent to external services.

## Why Does This Exist?

Migrating from Datadog to Grafana is tedious. Dashboards contain dozens (or hundreds) of widgets, each with custom queries, aggregations, tags, and layout positions. Doing this manually is:

- **Error-prone** — easy to mistype metric names or lose tag filters
- **Time-consuming** — a single dashboard can take hours to recreate
- **Inconsistent** — different people will recreate the same dashboard differently

The Observability Porter automates this with 100% predictability and full auditability.

---

## Capabilities

### Supported Datadog Widget Types (45 types)

#### Core Visualization Widgets

| Datadog Type | Grafana Type | Notes |
|---|---|---|
| `timeseries` | `timeseries` | Direct mapping |
| `query_value` | `stat` | Single-value display |
| `toplist` | `bargauge` | Ranked value display |
| `change` | `timeseries` | Change over time |
| `distribution` | `histogram` | Value distribution |
| `heatmap` | `heatmap` | Heat map visualization |
| `treemap` | `piechart` | Hierarchical data |
| `scatterplot` | `xychart` | Scatter plot |
| `sunburst` | `piechart` | Hierarchical breakdown |
| `geomap` | `geomap` | Geographic visualization |

#### Infrastructure & Host Widgets

| Datadog Type | Grafana Type | Notes |
|---|---|---|
| `hostmap` | `heatmap` | Host density visualization |
| `check_status` | `stat` | Health check status |
| `manage_status` | `stat` | Status management |
| `servicestat` | `stat` | Service statistics |
| `slo` | `stat` | SLO display |

#### Log & Event Widgets

| Datadog Type | Grafana Type | Notes |
|---|---|---|
| `event_stream` | `logs` | Event timeline |
| `event_timeline` | `logs` | Event timeline |
| `log_stream` | `logs` | Log stream panel |
| `search` | `logs` | Log search |
| `rum_stream` | `logs` | Real User Monitoring stream |
| `audit` | `logs` | Audit trail |

#### Alert & Security Widgets

| Datadog Type | Grafana Type | Notes |
|---|---|---|
| `alert_graph` | `alertlist` | Alert visualization |
| `alert_value` | `alertlist` | Alert value display |
| `alert_composite` | `alertlist` | Composite alert |
| `security_signal` | `alertlist` | Security signals |

#### Service & Trace Widgets

| Datadog Type | Grafana Type | Notes |
|---|---|---|
| `service_map` | `nodeGraph` | Service dependency map |
| `trace_service` | `nodeGraph` | Trace visualization |
| `topology` | `nodeGraph` | Topology view |
| `trace_search` | `text` | APM trace search |

#### Table & Data Widgets

| Datadog Type | Grafana Type | Notes |
|---|---|---|
| `query_table` | `table` | Tabular data |
| `idp_list` | `table` | Developer portal list |
| `ci_pipelines_list` | `table` | CI pipeline list |
| `ci_tests` | `table` | CI test results |
| `workflow_executions` | `table` | Workflow execution history |

#### Text & Layout Widgets

| Datadog Type | Grafana Type | Notes |
|---|---|---|
| `note` | `text` | Text/notes panel |
| `run_workflow` | `text` | Workflow panel |
| `iframelink` | `text` | External link panel |
| `image` | `text` | Static image display |
| `embed` | `text` | Embedded content |
| `free_text` | `text` | Free text annotation |
| `appsec` | `text` | Application security |
| `ci_pipelines` | `text` | CI pipeline visualization |
| `group` | `row` | Panel grouping |
| `powerpack` | `row` | Composite widget container |
| `composite` | `row` | Composite widget |

### DQL-to-PromQL Transpilation

| Feature | Datadog Syntax | PromQL Output |
|---|---|---|
| **Aggregation: avg** | `avg:system.cpu.idle` | `avg(system.cpu.idle)` |
| **Aggregation: max** | `max:system.mem.used` | `max(system.mem.used)` |
| **Aggregation: min** | `min:system.disk.free` | `min(system.disk.free)` |
| **Aggregation: sum** | `sum:system.net.bytes_rcvd` | `sum(system.net.bytes_rcvd)` |
| **Aggregation: last** | `last:system.uptime` | `system.uptime` (no wrapper) |
| **Rollup** | `.rollup(5m)` | `[5m]` (range vector) |
| **Counter** | `.as_count()` | `increase(...[1m])` |
| **Tags** | `{host:server1,env:prod}` | `{host="server1", env="prod"}` |
| **Group By** | `by {host,service}` | `by (host, service)` |

### Metric Name Mapping (150+ entries)

The built-in `mapping.yaml` covers:

| Category | Metric Count | Examples |
|---|---|---|
| **CPU** | 15 | `system.cpu.idle` → `node_cpu_seconds_total` |
| **Memory** | 20 | `system.mem.used` → `node_memory_MemTotal_bytes` |
| **Swap** | 5 | `system.swap.free` → `node_memory_SwapFree_bytes` |
| **Disk** | 15 | `system.disk.used` → `node_filesystem_size_bytes` |
| **Disk I/O** | 10 | `system.io.r_s` → `node_disk_reads_completed_total` |
| **Load Average** | 3 | `system.load.1` → `node_load1` |
| **Network** | 20 | `system.net.bytes_rcvd` → `node_network_receive_bytes_total` |
| **System** | 8 | `system.uptime` → `node_time_seconds` |
| **Docker** | 15 | `docker.cpu.usage` → `container_cpu_usage_seconds_total` |
| **Kubernetes** | 10 | `kubernetes.cpu.requests` → `kube_pod_container_resource_requests_cpu_cores` |
| **MySQL** | 15 | `mysql.queries` → `mysql_global_status_queries` |
| **PostgreSQL** | 15 | `postgresql.connections` → `pg_stat_activity_count` |
| **Redis** | 15 | `redis.clients.connected` → `redis_connected_clients` |
| **Nginx** | 8 | `nginx.connections.active` → `nginx_connections_active` |
| **Apache** | 6 | `apache.busy_workers` → `apache_workers{state="busy"}` |
| **JVM** | 9 | `jvm.mem.heap.used` → `jvm_memory_bytes_used{area="heap"}` |
| **AWS CloudWatch** | 15 | `aws.ec2.cpuutilization` → `aws_ec2_cpuutilization_average` |
| **GCP Monitoring** | 5 | `gce.instance.cpu.utilization` → `compute.googleapis.com/instance/cpu/utilization` |

### Graceful Failure & Audit Reporting

When the tool encounters a Datadog feature it cannot translate (e.g., ML-based anomaly detection), it:

1. **Skips** the widget in the Grafana output (no broken panels)
2. **Logs** a detailed warning in the audit reports
3. **Suggests** how to recreate the feature manually in Grafana

**Unsupported functions detected:**
- `anomalous()` / `anomaly()` — Datadog ML anomaly detection
- `watchdog()` — Datadog Watchdog automated alerting
- `forecast()` / `predict()` — Datadog forecasting
- `ml()` / `trend()` / `seasonal()` — Datadog ML functions

### Layout Preservation

Datadog uses a **12-column grid**. Grafana uses a **24-column grid**. The tool automatically:
- Doubles widget widths (6 → 12, 4 → 8, etc.)
- Preserves Y positions and heights
- Maintains relative panel positioning

---

## Installation

### From Source (Recommended)

```bash
# Clone the repository
git clone <repo-url>
cd datadogtografanamigrator

# Build the binary
go build -o bin/porter ./cmd/porter

# Verify it works
./bin/porter --help
```

### Using Make

```bash
# Build
make build

# Build for all platforms (linux, darwin, windows)
make build-all

# Build WASM module for web integration
make wasm

# Run with sample data
make run
```

### Prerequisites

- **Go 1.26+** — The tool is written in Go for native performance and single-binary distribution
- No other dependencies required

---

## Usage

### Basic Migration

```bash
porter migrate dashboard.json
```

This produces:
- `grafana_export.json` — The Grafana dashboard JSON (ready to import)
- `migration_debt.html` — Detailed HTML report of unsupported features
- `migration_debt.txt` — Text summary of migration issues

### Full Options

```bash
porter migrate dashboard.json \
  --output grafana_dashboard.json \
  --mapping custom_mapping.yaml \
  --report-dir ./reports \
  --verbose
```

### Dry Run (Validation Only)

```bash
porter migrate dashboard.json --dry-run
```

Validates the input file, parses it, and reports what would happen — without writing any output files.

### Flags Reference

| Flag | Shorthand | Description | Default |
|---|---|---|---|
| `--output` | `-o` | Output Grafana JSON file path | `grafana_export.json` |
| `--mapping` | `-m` | Custom metric mapping YAML file | `mapping.yaml` (built-in) |
| `--report-dir` | | Directory for audit reports | `.` (current directory) |
| `--dry-run` | | Validate input without writing output | `false` |
| `--verbose` | `-v` | Enable verbose output | `false` |

---

## Importing into Grafana

1. Open Grafana → Dashboards → Import
2. Upload `grafana_export.json` or paste its contents
3. Select your Prometheus datasource
4. Click Import

The dashboard will appear with all panels, queries, and layout preserved.

---

## Custom Metric Mapping

The default `mapping.yaml` covers 150+ common metrics. For custom or proprietary Datadog metrics, create your own mapping file:

```yaml
mapping:
  myapp.custom.latency: http_request_duration_seconds
  myapp.custom.errors: http_requests_total{status=~"5.."}
  myapp.custom.throughput: http_requests_total
```

Then use it with:

```bash
porter migrate dashboard.json -m my_mapping.yaml
```

Unmapped metrics pass through unchanged — the tool won't fail on unknown metric names.

---

## Migration Debt Reports

### HTML Report (`migration_debt.html`)

A styled HTML report containing:
- Summary of total issues, unsupported features, and errors
- Table of each skipped widget with severity, ID, message, and recreation suggestion
- Color-coded rows (red=error, yellow=warning, blue=info)

### Text Report (`migration_debt.txt`)

A plain-text summary for quick review or CI/CD pipeline integration:
- Timestamp and total issue count
- Each warning with severity, widget ID, message, and suggestion

---

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     CLI (cobra)                              │
│              porter migrate dashboard.json                   │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  1. PARSER (Front-End)                                      │
│  • Validates Datadog JSON against schema (v2/v3)            │
│  • "De-sugars" Datadog-specific constructs                  │
│  • Produces InternalObject                                  │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  2. IR BUILDER                                              │
│  • Maps InternalObject → DashboardIR (vendor-neutral)       │
│  • Widget type mapping (45 types)                           │
│  • Layout calculation (12-col → 24-col)                     │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  3. TRANSFORMER (Middle-End)                                │
│  • Metric name resolution (150+ mappings)                   │
│  • Aggregation translation (avg:, max:, min:, sum:, last:)  │
│  • DQL → PromQL (.rollup(), .as_count(), tags)              │
│  • Unsupported function detection                           │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  4. SERIALIZER (Back-End)                                   │
│  • Produces valid Grafana Dashboard JSON (schema v40)       │
│  • Prometheus datasource configuration                      │
│  • Panel targets with PromQL queries                        │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  5. AUDIT LOGGER                                            │
│  • Collects warnings throughout pipeline                    │
│  • Generates migration_debt.html                            │
│  • Generates migration_debt.txt                             │
└─────────────────────────────────────────────────────────────┘
```

### Why an Intermediate Representation (IR)?

The IR is the key design decision. Instead of mapping Datadog directly to Grafana, we map Datadog → IR → Grafana. This means:

- **Add a new backend?** Write a new Serializer for the IR (InfluxDB, OpenObserve, etc.)
- **Add a new source?** Write a new Parser that produces the IR (New Relic, Dynatrace, etc.)
- **Build a web app?** Package the IR as a library — the core logic is framework-agnostic

---

## Project Structure

```
cmd/
  porter/              # CLI entry point (cobra commands)
  wasm/                # WASM entry point for web integration
internal/
  parser/              # Datadog JSON parser & IR builder
  ir/                  # Intermediate Representation types
  transform/           # DQL → PromQL transformer
  serializer/          # Grafana JSON serializer
  audit/               # Migration debt report generator
  schema/              # JSON schema definitions
  e2e/                 # End-to-end tests
pkg/
  porter/              # Public library API (for Phase 2 web app)
testdata/              # Sample dashboards for testing
mapping.yaml           # 150+ Datadog → Prometheus metric mappings
Makefile               # Build, test, lint, WASM targets
```

---

## Testing

```bash
# Run all tests
make test

# Run with verbose output
go test -v ./...

# Run only E2E tests
go test -v ./internal/e2e/

# Run a specific test
go test -v ./internal/e2e/ -run TestE2E_ComplexDashboard
```

### Test Coverage

| Test File | Tests | Coverage |
|---|---|---|
| `cmd_test.go` | 5 | Root command, migrate command, flags, subcommand discovery |
| `audit_test.go` | 9 | New, AddWarning, GetWarnings, HTML/text reports, suggestions |
| `ir_test.go` | 10 | All 6 Validate methods, AddPanel, PanelCount |
| `parser_test.go` | 4 | Parse, invalid input, metric extraction, widget type mapping |
| `schema_test.go` | 2 | Datadog validation (11 cases), Grafana validation (6 cases) |
| `serializer_test.go` | 2 | Serialization, empty title validation |
| `transform_test.go` | 5 | Aggregations, time functions, unsupported detection, tags, full transform |
| `transform_comprehensive_test.go` | 17 | Substring priority, empty inputs, multi-panel, rollup, as_count, case insensitivity, audit entries |
| `migrator_test.go` | 3 | Library API, schema version, invalid input |
| `e2e_test.go` | 16 | Full pipeline, complex dashboard, widget types, aggregations, time functions, unsupported functions, tags, grid positions, audit reports, invalid input, empty dashboard, metric mapping, JSON validity, all widget types, all metrics present |
| `comprehensive_test.go` | 24 | 60 metric category validations, mapping coverage (150+ entries), complex query patterns, unmapped passthrough, rollup values, aggregation prefixes, layout preservation, metadata, 45 widget type mappings, audit content, file generation, schema versioning, multi-widget same metric, no-query widgets, 100-panel performance, custom mapping override, datasource config, JSON output validity |

**Total: 97 tests across 11 test files, all passing.**

---

## Roadmap

### Phase 1 (Current) — Local Sovereign CLI
- [x] Go CLI binary with full migration pipeline
- [x] 150+ metric name mappings
- [x] 45 widget type mappings
- [x] DQL → PromQL transpilation
- [x] Graceful failure with audit reports
- [x] Comprehensive E2E test suite (97 tests)

### Phase 2 (Planned) — Web & Logic Upgrade
- [ ] WebAssembly module for browser-based migration portal
- [ ] Fuzzy logic approximation for Datadog ML functions
- [ ] Multi-backend support (InfluxDB, OpenObserve serializers)
- [ ] AWS CloudWatch / GCP Monitoring advanced mappings
- [ ] REST API for server-side migration service

---

## License

Proprietary / Project-Specific

## Support

If this tool saved you time and you'd like to support its continued development:

[☕ Buy Me a Coffee](https://buymeacoffee.com/ashishpaul)
