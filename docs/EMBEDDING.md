# Embedded Analytics - DeftlyMetric

DeftlyMetric preserves Shaper's non-iframe JS/React embed SDK (`ui/src/embed.tsx`, `ui/vite.embed.ts`) and adds `server/deftly/embed.go`:
- Validates tenant claim binding (`policy.TenantID`).
- Enforces dashboard allowlist (`policy.AllowedDashboards`).
- Enforces JWT TTL ceiling (`policy.MaxTTL`).
- Validates white-label `#RRGGBB` accent color (`policy.PrimaryColor`).
