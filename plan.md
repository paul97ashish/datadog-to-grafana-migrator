# Implementation Plan: The Observability Porter

## Rate Limit Constraint
**20 API calls per minute** — All tool calls count toward this limit. Execution strategy:
- Batch independent file reads/writes together in parallel
- Progress tracking updates will be batched (update `progress.md` once per phase, not per task)

---

## Phase 1: Project Foundation
- **1.1** Initialize Go module, set up directory structure (`cmd/porter/`, `internal/parser/`, `internal/ir/`, `internal/transform/`, `internal/serializer/`, `internal/audit/`, `internal/schema/`, `pkg/`, `testdata/`), add dependencies (`spf13/cobra`, `jsonschema`), configure linting/testing
- **1.2** Create Datadog Dashboard JSON schema (v2/v3), Grafana Dashboard JSON schema (v12+), schema validation utilities

## Phase 2: Core Data Structures (IR)
- **2.1** Define `DashboardIR`, `PanelIR`, `QueryIR`, `MetricIR`, `TimeRangeIR`, `GridPositionIR` structs with validation and JSON serialization
- **2.2** Define `DatadogDashboard`, `DatadogWidget`, `DatadogQuery`, `DatadogDefinition` structs

## Phase 3: Parser Module (Front-End)
- **3.1** JSON file reader, schema validation, "de-sugaring" logic, v2/v3 schema handling, error handling
- **3.2** IR Builder: Map DD structs -> IR structs, handle unsupported widgets (graceful failure), unit tests

## Phase 4: Transformation Engine (Middle-End)
- **4.1** Create `mapping.yaml` with default metric mappings, implement lookup logic, support custom mapping via CLI flag
- **4.2** Parse DD scope prefixes (`avg:`, `max:`, `min:`, `sum:`), map to PromQL aggregation functions
- **4.3** DQL-to-PromQL: `.rollup()` -> range vectors, `.as_count()` -> `increase()`, arithmetic ops, tag filtering, `by{}` clauses
- **4.4** Detect proprietary DD functions (`anomalous()`, `watchdog()`, `forecast()`), flag for audit, graceful failure

## Phase 5: Grafana Serializer (Back-End)
- **5.1** Map IR -> Grafana Dashboard JSON (v12+), panel definitions, datasource configs, time ranges, templating
- **5.2** 12-column (DD) -> 24-column (Grafana) grid mapping, `gridPos` calculation, overlap handling
- **5.3** Inject PromQL into panel targets, set ref IDs, legend format, visualization type mapping
- **5.4** Write output JSON, support custom output path, pretty-print

## Phase 6: Audit Logger & Migration Debt Report
- **6.1** Warning collector throughout pipeline, categorize warnings (unsupported functions, unmapped metrics, layout issues)
- **6.2** Generate `migration_debt.html` with summary, unsupported features list, placeholder links/suggestions
- **6.3** Generate `report.txt` summary with migration statistics

## Phase 7: CLI Interface
- **7.1** Root `porter` command with cobra, version flag, global flags (verbose, quiet, config)
- **7.2** `porter migrate <input.json>` command with flags (`--output`, `--mapping`, `--report-dir`, `--dry-run`), full pipeline execution, progress output, error handling

## Phase 8: Testing
- **8.1** Unit tests for all components (parser, IR builder, metric mapping, aggregation, transpilation, grid calc, serializer, audit)
- **8.2** Integration tests (end-to-end with sample DD Timeboard, validate Grafana JSON, verify PromQL syntax)
- **8.3** Test data: simple CPU dashboard, complex multi-widget, dashboard with unsupported functions, edge cases

## Phase 9: Documentation & Packaging
- **9.1** README.md, CLI help text, mapping file docs, migration debt report docs
- **9.2** Cross-platform `go build`, Makefile (build, test, lint), CI/CD configuration

## Phase 10: Phase 2 Preparation
- **10.1** Clean `pkg/` interfaces, public API documentation, library usage examples
- **10.2** WASM readiness: verify no OS-specific deps, add WASM build target

---

## Progress Tracking
Progress is recorded in `progress.md` and updated once per phase to stay within rate limits.
