# License Audit - DeftlyMetric

- **Audit Date:** 2026-12-22
- **Upstream Commit:** `022ddfc0f7a2a418ff80a1c90203a5b7bb2c52c5` (`taleshape-com/shaper` `v0.9.8`)
- **Project License:** Mozilla Public License 2.0 (`MPL-2.0`)

## 1. MPL-2.0 Compliance Summary

| Requirement | Status | Details |
|---|---|---|
| Preserve original `LICENSE` | Compliant | Original MPL-2.0 text unmodified |
| Preserve upstream copyright notices | Compliant | `Taleshape OÜ` notices preserved in `README.md`, `docs/ATTRIBUTION.md`, and upstream source files |
| Modified MPL-2.0 files remain MPL-2.0 | Compliant | All modified and new Go files carry `// SPDX-License-Identifier: MPL-2.0` |
| No silent relicensing | Compliant | Repository remains licensed under MPL-2.0 |
| Clear provenance separation | Compliant | Documented in `docs/PROVENANCE.md` and `docs/CONTRIBUTION_TRACKER.md` |

## 2. Major Dependency Licenses

- **Go (`go.mod`):** `duckdb-go/v2` (MIT), `echo/v4` (MIT), `golang-jwt/jwt/v5` (MIT), `lib/pq` (MIT), `sqlx` (MIT), `excelize/v2` (BSD-3-Clause), `chromedp` (MIT), `nats-server/v2` & `nats.go` (Apache-2.0), `prometheus/client_golang` (Apache-2.0), `modernc.org/sqlite` (BSD-3-Clause), `testify` (MIT).
- **Frontend (`package.json`):** `react` & `react-dom` (MIT), `vite` (MIT), `echarts` (Apache-2.0), `@radix-ui/*` (MIT), `@tanstack/react-router` (MIT), `monaco-editor` (MIT), `tailwindcss` (MIT), `date-fns` (MIT), `lodash` (MIT).

## 3. Verdict

**COMPLIANT** under Mozilla Public License 2.0.
