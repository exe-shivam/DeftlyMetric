# Code Provenance - DeftlyMetric

- **Upstream Source:** `https://github.com/taleshape-com/shaper`
- **Imported Revision:** `022ddfc0f7a2a418ff80a1c90203a5b7bb2c52c5` (`v0.9.8`)
- **Import Strategy:** Preserved full upstream Git history on `upstream/main`; all DeftlyMetric additions are committed on top of `022ddfc0f7a2a418ff80a1c90203a5b7bb2c52c5` with verified authorship (`Shivam Jaiswal <shivamkumarx100@gmail.com>`).

## Component Ownership

1. **Upstream-Origin (Taleshape OÜ, MPL-2.0):** `main.go`, `server/core/*`, `server/web/*`, `server/ingest/*`, `server/pdf/*`, `server/snapshots/*`, `server/metrics/*`, `server/dev/*`, `server/util/*`, `ui/src/*` (except modified metadata in `ui/index.html`), `npm-package/`, `pip-package/`.
2. **New DeftlyMetric Code (Deftly Solutions, MPL-2.0):** `server/deftly/*` (workspace management, RBAC, tenant isolation, metric governance, KPI catalog, versioning, dependency graph, business BI templates, connector management & SSRF guard, credential rotation policy, embed JWT policy, report scheduling, alert evaluation, export safety, SQL resource guard, query profiler, audit redaction, HTTP security middleware, webhook replay guard), `compose/docker-compose.yml`, and `docs/*`.
3. **Modified Upstream Files (MPL-2.0):** `ui/index.html`, `README.md`, `server/web/routes.go` (security header middleware hook, if applied), `.github/workflows/ci.yml` (least-privilege permissions).
