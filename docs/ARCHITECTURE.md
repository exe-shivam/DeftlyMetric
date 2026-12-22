# DeftlyMetric Architecture

DeftlyMetric preserves the upstream Go + DuckDB + Echo v4 + embedded React/Vite architecture from `taleshape-com/shaper` while adding cleanly separated domain packages under `server/deftly/`:

- **Authorization & Tenancy (`rbac.go`, `workspace.go`, `tenant.go`):** Org-scoped workspaces, email-bound hashed invitations, `owner > admin > analyst > viewer` RBAC, dashboard ownership, and PostgreSQL RLS session variable validation.
- **Auth & Edge Security (`auth_hardening.go`, `sso.go`, `middleware.go`, `webhook.go`, `audit.go`):** Constant-time token checks, session TTL clamping, sliding-window rate limiter, OIDC/SSO claim verification, `X-Request-ID` & security headers middleware, HMAC webhook replay guard, and recursive secret redaction.
- **Metric Governance (`metrics_catalog.go`, `metrics_kpi.go`, `metrics_validation.go`, `metrics_versioning.go`):** Governed KPI catalog, cycle-safe topological dependency resolver, read-only expression validation, immutable SHA-256 versioning, and rollback.
- **BI Templates (`templates_*.go`):** Validated DuckDB/Shaper SQL template packs with sample datasets for Sales, Agency, Marketing, Finance/SaaS, Inventory, E-commerce, and Retention.
- **Connectors & Embedding (`connectors.go`, `credentials.go`, `embed.go`):** SSRF-safe endpoint validator, timeout/retry clamping, credential rotation policy, and embedded JWT/white-label policy enforcement.
- **Reporting & Query Safety (`scheduler.go`, `alerts.go`, `export.go`, `sqlguard.go`, `query_perf.go`):** Cron schedule validation, exponential retry backoff, cooldown-deduped alert rules, CSV formula neutralization, SQL resource budgets, and p50/p95 query latency tracking.
