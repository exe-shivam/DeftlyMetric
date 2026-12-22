# Workspaces & RBAC - DeftlyMetric

`server/deftly/workspace.go` and `server/deftly/rbac.go` provide org-scoped workspaces, email-bound hashed invitations, and hierarchical RBAC:

| Permission | Owner | Admin | Analyst | Viewer |
|---|---|---|---|---|
| `dashboard:read`, `metric:read` | Yes | Yes | Yes | Yes |
| `dashboard:write`, `metric:write` | Yes | Yes | Yes | No |
| `metric:approve`, `connector:manage`, `embed:manage`, `member:invite`, `member:remove`, `audit:read`, `workspace:config` | Yes | Yes | No | No |
| `member:role` | Yes | No | No | No |
