# DeftlyMetric Security Model

Preserves all upstream Shaper security controls (`sql_validation.go`, `pg_session_vars.go`, `bcrypt`, scoped JWT/API keys, non-root container) and layers additional DeftlyMetric defenses:

- **SQL Security:** `ValidateSQLBudget` caps query length (64 KB default), clamps execution timeout (1s..30s), and blocks dangerous file/OS functions (`read_blob`, `read_text`, `getenv`, `system`, `shell`, `COPY ... TO`).
- **Tenant Isolation & RLS:** `AssertSameTenant` and `PostgresRLSSessionVars` enforce strict org/workspace scoping.
- **SSRF & Credential Safety:** `ValidateConnectorEndpoint` blocks non-HTTPS HTTP connectors, embedded URL credentials, loopback/private/link-local/metadata IPs. `IsValidSecretRef` ensures `{{secrets.*}}` placeholders are used instead of plaintext secrets.
- **Export Safety:** `SanitizeExportFilename` prevents path traversal; `NeutralizeCSVCell` stops spreadsheet formula injection.
- **Webhook & SSO Safety:** `VerifyWebhook` uses HMAC-SHA256 + `hmac.Equal` with a 300 s replay window; `ValidateSSOClaims` verifies issuer, audience, verified email, domain allowlist, expiration, and nonce.
- **Audit Redaction:** `RedactAuditDetails` recursively masks `password`, `secret`, `token`, `api_key`, `authorization`, `cookie`, and `private_key`.
