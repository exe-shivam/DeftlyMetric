# Security Baseline - `taleshape-com/shaper`

Audited against commit `022ddfc0f7a2a418ff80a1c90203a5b7bb2c52c5` (`v0.9.8`) on **2026-12-22**.

## 1. Existing Controls (Preserved)

1. **SQL Validation (`server/core/sql_validation.go`):** Allowlist of read-only and controlled temp/macro statements; rejects `PRAGMA` in tasks and blocks transaction control (`BEGIN`/`COMMIT`/`ROLLBACK`/`ABORT`) in wrapped forms; checks PostgreSQL `ATTACH` directives.
2. **PostgreSQL RLS (`server/core/pg_session_vars.go`):** Validates `pg-session-vars-prefix`, disables `pg_use_ctid_scan` before `SET lock_configuration = true`, and rolls back transactions cleanly on error.
3. **JWT & Scoped API Keys (`server/core/auth.go`, `server/web/routes.go`):** Constant-time checks, dashboard-scoped JWT route restrictions (`isAllowedDashboardRoute` allows only `GET /api/dashboards/:id` and downloads), explicit permission scopes on API keys.
4. **Password Hashing:** `golang.org/x/crypto/bcrypt`.
5. **Rate Limiting & Vulnerability Scanning:** Echo `rate` limiter and `osv-scanner.toml` + `.github/workflows/security.yml`.
6. **Non-Root Container:** `Dockerfile` runs as non-root `shaper` user via `gosu`, pinned Debian base digest, minimal `chromedp/headless-shell` digest.

## 2. Security Hardening Targets for DeftlyMetric

- Add **workspace isolation & RBAC policy engine** (`server/deftly/rbac.go`, `server/deftly/workspace.go`) enforcing server-side tenant/workspace checks.
- Add **API security headers & X-Request-ID middleware** (`server/deftly/middleware.go`) setting `nosniff`, `DENY`, `Referrer-Policy`, `CORP`, and `Cache-Control: no-store` on `/api/`.
- Add **SQL resource budget & extra safety checks** (`server/deftly/sqlguard.go`) enforcing max query length, row limits, and rejecting dangerous DuckDB/file-system exfiltration functions in untrusted contexts.
- Add **connector SSRF protection & credential rotation policy** (`server/deftly/connectors.go`, `server/deftly/credentials.go`) rejecting private/loopback/link-local/metadata URLs and flagging expired credentials.
- Add **CSV formula-injection neutralization** (`server/deftly/export.go`) prefixing cells starting with `=`, `+`, `-`, `@`, `\t`, `\r`.
- Add **JWT embed policy validator** (`server/deftly/embed.go`) enforcing tenant claim binding, TTL caps, and allowed dashboard IDs.
- Add **webhook signature & 300 s replay guard** (`server/deftly/webhook.go`) using HMAC-SHA256 and `hmac.Equal`.
- Add **audit secret redaction** (`server/deftly/audit.go`) ensuring credentials never appear in logs or audit payloads.
