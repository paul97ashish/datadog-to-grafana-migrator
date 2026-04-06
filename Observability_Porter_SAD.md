# Software Architecture Document (SAD): The Observability Porter
**Project Title:** The Observability Porter (Datadog-to-Grafana Deterministic Transpiler)  
**Version:** 1.0.0  
**Date:** April 2026  
**Status:** Baseline Architecture (User Approved)

---

## 1. Executive Summary
**The Observability Porter** is a high-performance, deterministic compiler designed to automate the migration of monitoring dashboards from Datadog to Grafana. By utilizing a "No-AI" approach, it ensures 100% data privacy and predictable, bit-perfect logic translation. 

The architecture is built on a **"Compiler-Pipeline"** model, separating the source-specific parsing from the target-specific generation. This design directly supports the project's long-term goal of evolving from a CLI tool into a full-scale web application with multiple backend support (e.g., InfluxDB).

---

## 2. Goals & Constraints

### 2.1 Primary Goals (Phase 1)
* **Deterministic Translation:** Re-create Datadog Timeboards in Grafana v12+ using PromQL (Prometheus/Mimir).
* **Local-First Security:** Run as a standalone binary in Go to ensure infrastructure metadata never leaves the user's environment.
* **Auditability:** Generate a "Migration Debt Report" identifying unsupported proprietary Datadog features (e.g., Watchdog, Anomalies).

### 2.2 Future Extensibility (Phase 2)
* **Web App Integration:** The core logic must be packageable as a library for a Go-based web backend.
* **Logic Approximation:** Move from "Graceful Failure" to "Fuzzy Matching" for proprietary Datadog functions.
* **Multi-Backend Support:** Ability to swap Prometheus for InfluxDB or OpenObserve via new Serializer modules.

---

## 3. High-Level Architecture

The system follows a classic **Pipe-and-Filter** architecture:

1.  **Ingress:** User provides a Datadog Dashboard JSON (v2/v3 schema).
2.  **Parser (Front-End):** Validates and "de-sugars" Datadog-specific JSON into a clean internal format.
3.  **Intermediate Representation (IR):** A vendor-neutral, tree-based representation of the dashboard’s intent.
4.  **Transformation Engine (Middle-End):** Performs metric name resolution and DQL-to-PromQL transpilation.
5.  **Serializer (Back-End):** Produces a valid Grafana Dashboard JSON and a Human-Readable Audit Log.

---

## 4. Component Deep Dive

### 4.1 The Intermediate Representation (IR) — The Core Secret
To "keep options open," we do not map Datadog directly to Grafana. Instead, we map Datadog to an internal **Dashboard IR**.
* **Benefit:** If you want to add a Web App or a different backend (InfluxDB), you only need to write a new "Serializer" for the IR, without touching the Datadog Parser.

### 4.2 The Transformation Engine (DQL -> PromQL)
This is the most complex component. It handles the deterministic translation of:
* **Metric Naming:** Uses a static `mapping.yaml` to convert `system.cpu.idle` to `node_cpu_seconds_total`.
* **Aggregation Functions:** Maps `avg:`, `max:`, `min:`, and `sum:` prefixes.
* **Time Logic:** Translates `.rollup()` and `.as_count()` into Prometheus range vectors (e.g., `[1m]`) and `increase()` functions.

### 4.3 Error Handling: The Migration Debt Report
Since we are starting with **Graceful Failure**, any widget using a proprietary Datadog "Black Box" function (e.g., `anomalous()`) will be:
1.  **Skipped** in the final Grafana JSON.
2.  **Logged** in a detailed `migration_debt.html` report with a placeholder link suggesting how to recreate it in Grafana manually.

---

## 5. Technology Stack (2026 Baseline)

* **Language:** **Go v1.26**.
    * *Why:* Native performance, excellent JSON handling, and statically linked binaries for easy "Local CLI" distribution.
* **Target Backend:** **Prometheus v3.11.0 / Grafana v12.4**.
* **CLI Framework:** `spf13/cobra` (The industry standard for Go CLIs).
* **Validation:** `jsonschema` for validating input/output against platform-specific schemas.

---

## 6. Data Flow Diagram (Logical)

1.  **CLI Input** (`porter migrate dashboard.json`)
2.  **Parser Module** -> Validates DD Schema -> Produces `InternalObject`
3.  **IR Builder** -> Maps `InternalObject` to `DashboardIR` (Vendor Neutral)
4.  **PromQL Transformer** -> Crawls `DashboardIR`, replaces DD Query strings with PromQL strings.
5.  **Grafana Serializer** -> Takes `DashboardIR`, calculates `gridPos` (12-col to 24-col map), and outputs `grafana_export.json`.
6.  **Audit Logger** -> Collects warnings and produces `report.txt`.

---

## 7. Operational Roadmap

### **Phase 1: The "Local Sovereign" CLI (Current)**
* Build the Go CLI binary.
* Implement 1:1 mapping for standard Infrastructure metrics (CPU, Mem, Disk).
* Release with "Graceful Failure" reporting.

### **Phase 2: The "Web & Logic" Upgrade**
* **App Migration:** Wrap the Go logic in a Wasm (WebAssembly) module or a REST API to build a browser-based migration portal.
* **Logic Approximation:** Implement "Fuzzy Logic" to try and simulate Datadog ML functions using Prometheus recording rules.
* **Advanced Mapping:** Support for Cloud-specific integrations (AWS CloudWatch, GCP Monitoring).

---
**Author:** Gemini AI Collaboration  
**License:** Proprietary / Project-Specific  
