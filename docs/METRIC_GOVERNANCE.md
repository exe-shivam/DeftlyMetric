# Metric Governance - DeftlyMetric

- **Catalog (`metrics_catalog.go`):** Workspace-scoped KPI registry preventing deletion of metrics referenced by downstream KPIs.
- **Dependency Resolver (`metrics_kpi.go`):** Topological sort rejecting cycles and missing dependencies.
- **Validation (`metrics_validation.go`):** Safe identifier regex, owner requirement, format allowlist (`currency`, `percent`, `number`, `duration`), and SQL injection/terminator rejection.
- **Versioning (`metrics_versioning.go`):** Append-only SHA-256 snapshots and non-destructive rollback (creates a new version copying target definition).
