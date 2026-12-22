// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestAuditLogRedactsSecrets(t *testing.T) {
	log := NewAuditLog()
	ev := log.Record("ws_1", "u_1", "connector.updated", "conn_pg", map[string]any{
		"host":     "db.internal",
		"password": "my-password",
		"nested":   map[string]any{"token": "tok_secret", "safe": 1},
	})
	if ev.Details["password"] != "[REDACTED]" {
		t.Fatalf("password was not redacted: %v", ev.Details)
	}
	nested := ev.Details["nested"].(map[string]any)
	if nested["token"] != "[REDACTED]" || nested["safe"] != 1 {
		t.Fatalf("nested redaction failed: %v", nested)
	}
	if len(log.List("ws_2")) != 0 {
		t.Fatal("audit log must isolate workspaces")
	}
}
