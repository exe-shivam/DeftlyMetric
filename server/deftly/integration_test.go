// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestDeftlyMetricEndToEndLifecycle(t *testing.T) {
	now := time.Now()
	mgr := NewWorkspaceManager()
	ws, err := mgr.CreateWorkspace("org_deftly", "Revenue", "revenue-bi", "u_owner")
	if err != nil {
		t.Fatalf("create workspace: %v", err)
	}
	inv, err := mgr.Invite(ws.ID, "u_owner", "bi@deftly.dev", RoleAnalyst, time.Hour)
	if err != nil {
		t.Fatalf("invite: %v", err)
	}
	if _, err := mgr.AcceptInvite(inv, "u_analyst", "bi@deftly.dev"); err != nil {
		t.Fatalf("accept invite: %v", err)
	}
	if err := mgr.CheckAccess(ws.ID, "u_analyst", PermMetricWrite); err != nil {
		t.Fatalf("analyst permission check: %v", err)
	}

	cat := NewMetricCatalog()
	mrr, err := cat.Upsert(MetricDefinition{
		ID:          "mrr",
		WorkspaceID: ws.ID,
		Name:        "MRR",
		Expression:  "SUM(amount)",
		Format:      "currency",
		OwnerID:     "u_analyst",
	})
	if err != nil {
		t.Fatalf("upsert mrr: %v", err)
	}
	hist := NewMetricVersionHistory()
	snap := hist.Record(mrr, "u_analyst")
	if snap.Version != 1 {
		t.Fatalf("expected version 1, got %d", snap.Version)
	}

	if err := ValidateSQLBudget("SELECT mrr FROM metrics", DefaultQueryBudget()); err != nil {
		t.Fatalf("sql budget: %v", err)
	}
	if err := ValidateConnectorEndpoint("http", "https://api.example.com/v1"); err != nil {
		t.Fatalf("connector endpoint: %v", err)
	}
	if err := ValidateEmbedRequest(EmbedPolicy{TenantID: ws.OrgID, AllowedDashboards: []string{"dash-rev"}, MaxTTL: time.Hour, PrimaryColor: "#2563eb"}, ws.OrgID, "dash-rev", 15*time.Minute); err != nil {
		t.Fatalf("embed policy: %v", err)
	}
	if !EvaluateAlert(AlertRule{ID: "r1", MetricID: "mrr", Operator: "lt", Threshold: 10000, Cooldown: time.Hour}, 8500, now) {
		t.Fatal("expected alert to fire")
	}
	audit := NewAuditLog()
	audit.Record(ws.ID, "u_analyst", "metric.created", "mrr", map[string]any{"secret": "hidden"})
	if audit.List(ws.ID)[0].Details["secret"] != "[REDACTED]" {
		t.Fatal("expected redacted audit secret")
	}
}
