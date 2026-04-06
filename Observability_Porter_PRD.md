# PRD: The Observability Porter (v1.0)
**Project Title:** The Observability Porter  
**Version:** 1.0 (Deterministic / No-AI)  
**Date:** April 2026  

---

## 1. Executive Summary
**Product Vision:** To provide a 100% deterministic, secure, and bit-perfect migration path for observability dashboards, moving from Datadog JSON to Grafana JSON.

**The "No-AI" Mandate:** To ensure data privacy and 100% reliability, the tool uses a **syntax-aware compiler architecture** instead of LLMs. This ensures no proprietary metadata, infrastructure details, or PII are sent to external AI providers.

---

## 2. Target Audience
* **FinOps Lead:** Focused on reducing "Observability Tax" by moving high-volume metrics to Grafana/Mimir.
* **SRE / DevOps Engineer:** Tasked with the manual labor of recreating complex dashboards.
* **CTO/CISO:** Concerned about vendor lock-in and the security implications of feeding infrastructure data into LLMs.

---

## 3. Technical Architecture: The "Transpiler" Pipeline

The tool follows a classic compiler design to ensure a clean separation between source and target.

### **Phase 1: The Parser (Lexical Analysis)**
* Validates the Datadog JSON export against the Datadog Dashboard API schema.
* Extracts `widgets`, `template_variables`, and `layout` coordinates.

### **Phase 2: The Intermediate Representation (IR)**
* Converts the Datadog structure into a **Vendor-Neutral JSON Schema**.
* This IR describes the *intent* of the visualization (e.g., "Line Chart", "Average", "Metric Name") rather than the platform-specific implementation.

### **Phase 3: The Transformer (Deterministic Logic)**
* **Metric Rename Engine:** A lookup table maps Datadog names to Prometheus/OpenTelemetry equivalents (e.g., `system.cpu.idle` -> `node_cpu_seconds_total`).
* **Syntax Transpiler:** A recursive descent parser translates Datadog Query Language (DQL) into PromQL or LogQL.

### **Phase 4: The Serializer (Generation)**
* Wraps the transformed queries into a valid Grafana Dashboard JSON (v11.x+).
* Calculates `gridPos` by mapping Datadog's 12-column grid to Grafana's 24-column grid.

---

## 4. Functional Requirements

### **A. Query Language Translation (DQL -> PromQL)**
| Datadog Function | Prometheus/Grafana Equivalent | Logic Rule |
| :--- | :--- | :--- |
| `timeshift(bin, -3600)` | `offset 1h` | Map integer seconds to PromQL duration strings. |
| `rollup(avg, 60)` | `avg_over_time(...[1m])` | Convert rollup interval to range vector. |
| `as_count()` | `increase(...)` | Map counter reset logic to Prometheus `increase`. |

### **B. Layout Preservation**
* **Grid Mapping:** Maintain the visual hierarchy of the original dashboard.
* **Group Mapping:** Convert Datadog "Groups" into Grafana "Rows."

### **C. Audit & Reporting**
* **Compatibility Report:** Identifies "Unsupported Widgets" (e.g., proprietary Datadog ML monitors).
* **Source Comments:** Injects `# Source: [Original DQL]` as comments into the generated PromQL.

---

## 5. Non-Functional Requirements
* **Privacy:** 100% local execution. No external network calls.
* **Performance:** Transpile a 50-widget dashboard in <2 seconds.
* **Portability:** Distributed as a single binary (Go) or a Docker container.
* **Reliability:** Deterministic output—the same input always produces the same output.

---

## 6. Roadmap

### **Phase 1: Foundation**
* Support for Datadog **Timeboards**.
* Host (Linux/Windows) and AWS CloudWatch metric mapping.

### **Phase 2: Advanced Visualization**
* Support for **Screenboards** (free-form layouts).
* Datadog Logs -> Grafana Loki conversion logic.

### **Phase 3: The "Sovereign Exit"**
* Migration of Datadog Monitors to Grafana Alerting Rules.
* Migration of APM Service Maps to Grafana Tempo.

---
*Created for the "SaaS Exit" movement of 2026.*
