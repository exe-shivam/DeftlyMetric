# Upstream Forensic Audit - `taleshape-com/shaper`

- **Upstream Repository:** `https://github.com/taleshape-com/shaper`
- **Original Copyright Holder:** Taleshape OÜ (`Copyright © 2024-2026 Taleshape OÜ`)
- **Audited Commit SHA:** `022ddfc0f7a2a418ff80a1c90203a5b7bb2c52c5`
- **Branch:** `main`
- **Latest Tag:** `v0.9.8`
- **License:** Mozilla Public License 2.0 (`MPL-2.0`)
- **Audit Date:** 2026-12-22

## 1. Architecture Overview

Upstream Shaper is a single-binary Go + embedded React/Vite analytics platform powered by **DuckDB** (`duckdb-go/v2 v2.10506.0`), **SQLite** (`modernc.org/sqlite` / `mattn/go-sqlite3`), **PostgreSQL** (`lib/pq`), **Echo v4**, **embedded NATS JetStream**, **Chromedp** (PDF/PNG), and **Excelize** (XLSX):

| Directory | Responsibility |
|---|---|
| `main.go` | CLI entry point, server bootstrap, flags, config loading, migrations |
| `server/core/` | Core business logic: `auth.go`, `users.go`, `dashboard.go`, `dashboard_runner.go`, `sql_parser.go`, `sql_validation.go`, `pg_session_vars.go`, `stream_query.go`, `folder.go`, `tabs.go`, `task.go`, `schedule_task.go`, `run_task.go`, `keys.go`, `events.go`, `state.go`, `validate_dashboard.go` |
| `server/web/` | Echo v4 HTTP server, JWT middleware, `SetActor`, CORS, caching, CSS theming, routes, embedded UI & PDF views |
| `server/ingest/` | Streaming data ingestion into DuckDB |
| `server/pdf/` | Headless Chromium (Chromedp) PDF/PNG rendering |
| `server/snapshots/` | S3-compatible snapshot backup & restore |
| `server/metrics/` | Prometheus metrics exporter |
| `server/dev/` | Local dev CLI (`preview`, `pull`, `deploy`, `watch`, `validate`, `healthcheck`, `credentials`) |
| `server/util/` | DuckDB helpers, logger, signals, variable name validation |
| `ui/` | React 18, TypeScript 6, Vite 8, ECharts 6, Monaco Editor, TanStack Router, Tailwind CSS, standalone Embed SDK (`ui/src/embed.tsx`, `ui/vite.embed.ts`) |
| `npm-package/` & `pip-package/` | Cross-platform npm and PyPI wrapper packages |

## 2. Key Upstream Capabilities Preserved

- SQL-first DuckDB query engine (`::LABEL`, `::XAXIS`, `::CATEGORY`, `::BARCHART_STACKED`, etc.)
- SQL parsing & validation (`sql_parser.go`, `sql_validation.go`): allowlisted read-only statements, transaction-control statement blocking, PostgreSQL attach regex checks
- PostgreSQL Row-Level Security via `SET LOCAL` session variables (`pg_session_vars.go`, disabling `pg_use_ctid_scan`)
- JWT authentication (`echo-jwt/v4` + `golang-jwt/v5`), dashboard-scoped JWT route restriction (`isAllowedDashboardRoute`), API keys with explicit permission scopes
- Embedded analytics JS/React SDK (`ui/src/embed.tsx`) with white-label styling
- Automated scheduled tasks (`schedule_task.go`, `run_task.go`), CSV/XLSX/PDF/PNG exports

## 3. Identified Gaps & Extension Opportunities for DeftlyMetric

1. **No Multi-Workspace / Organization Management:** Upstream uses folders and single-instance users/API keys without explicit organization/workspace CRUD, member invitations, or workspace-scoped RBAC policy enforcement.
2. **No Metric Governance / Shared KPI Catalog:** SQL dashboards embed KPI logic ad hoc; there is no reusable KPI catalog with validation, semantic ownership, dependency tracking, or metric version history.
3. **No Prebuilt Business BI Templates:** Missing ready-to-use, validated SQL template packs for Sales, Marketing, Finance, Inventory, E-commerce, Customer Retention, Agency Reporting, and SaaS Subscriptions.
4. **No Dedicated Connector Registry / Credential Rotation Policy:** Missing centralized connector health diagnostics, retry/backoff policy, timeout clamping, and credential rotation age enforcement.
5. **No Dedicated Query Budget / Cost Guard Helper:** Needs reusable execution timeout clamping, row-limit enforcement, and suspicious-SQL pattern detection supplementing `sql_validation.go`.
6. **No Unified Alert Rule Evaluator & Export Integrity Helper:** Needs threshold/anomaly alert condition evaluation, delivery failure retry tracking, and CSV formula-injection neutralization for exports.
7. **No DeftlyMetric Branding, Docker Compose Stack & Full Governance Docs:** Upstream Dockerfile is single-image only; needs production-ready `compose/docker-compose.yml` with persistent volumes, health checks, resource limits, and comprehensive docs.
