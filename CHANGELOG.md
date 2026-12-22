# Changelog

## DeftlyMetric 1.0.0 - 2026-12-22

Initial DeftlyMetric release by **Deftly Solutions** (Shivam Jaiswal), derived from `taleshape-com/shaper` (`022ddfc0f7a2a418ff80a1c90203a5b7bb2c52c5`, `v0.9.8`, MPL-2.0).

### Added
- `server/deftly/` package (all under `MPL-2.0`):
  - `rbac.go`, `workspace.go`, `tenant.go`, `auth_hardening.go`, `sso.go`
  - `metrics_catalog.go`, `metrics_kpi.go`, `metrics_validation.go`, `metrics_versioning.go`
  - `templates_sales.go`, `templates_marketing.go`, `templates_finance.go`, `templates_inventory.go`
  - `connectors.go`, `credentials.go`, `embed.go`, `scheduler.go`, `alerts.go`, `export.go`
  - `sqlguard.go`, `query_perf.go`, `middleware.go`, `webhook.go`, `audit.go`, `integration_test.go`
- Production Compose stack: `compose/docker-compose.yml`.
- Frontend metadata rebrand in `ui/index.html`.
- Complete audit, license, provenance, architecture, security, workspace, governance, connector, embedding, deployment, backup/restore, testing, and roadmap docs.
