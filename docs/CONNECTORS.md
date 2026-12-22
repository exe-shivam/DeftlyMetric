# Connectors & Credential Management - DeftlyMetric

- `ClampConnectorPolicy` enforces timeouts (`1s..60s`) and retries (`0..5`).
- `ValidateConnectorEndpoint` requires `https://` for HTTP connectors, forbids embedded URL credentials, and blocks loopback/RFC1918/link-local/metadata IPs.
- `IsValidSecretRef` enforces `{{secrets.NAME}}` syntax.
- `IsRotationDue` flags credentials older than `MaxAgeDays` (default 90 days).
