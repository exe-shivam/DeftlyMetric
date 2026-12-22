// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestWorkspaceLifecycleAndIsolation(t *testing.T) {
	mgr := NewWorkspaceManager()
	ws1, err := mgr.CreateWorkspace("org-1", "Sales", "sales-ops", "u-owner")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ws2, err := mgr.CreateWorkspace("org-1", "Finance", "finance-ops", "u-fin")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tok, err := mgr.Invite(ws1.ID, "u-owner", "Analyst@Deftly.Dev", RoleAnalyst, time.Hour)
	if err != nil {
		t.Fatalf("invite failed: %v", err)
	}
	if _, err := mgr.AcceptInvite(tok, "u-evil", "evil@deftly.dev"); err == nil {
		t.Fatal("expected email mismatch error")
	}
	if _, err := mgr.AcceptInvite(tok, "u-analyst", "analyst@deftly.dev"); err != nil {
		t.Fatalf("accept failed: %v", err)
	}
	if _, err := mgr.AcceptInvite(tok, "u-analyst", "analyst@deftly.dev"); err == nil {
		t.Fatal("expected replay rejection")
	}

	mgr.AssignDashboard("dash-sales", ws1.ID)
	if !mgr.CanAccessDashboard("dash-sales", "u-analyst", PermDashboardWrite) {
		t.Fatal("analyst should write sales dashboard")
	}
	if mgr.CanAccessDashboard("dash-sales", "u-fin", PermDashboardRead) {
		t.Fatal("cross-workspace user must not read sales dashboard")
	}
	if err := mgr.CheckAccess(ws2.ID, "u-owner", PermDashboardRead); err == nil {
		t.Fatal("owner of ws1 must not access ws2")
	}
	if err := mgr.RemoveMember(ws1.ID, "u-owner", "u-analyst"); err != nil {
		t.Fatalf("remove failed: %v", err)
	}
	if mgr.CanAccessDashboard("dash-sales", "u-analyst", PermDashboardRead) {
		t.Fatal("removed member must lose access immediately")
	}
}
