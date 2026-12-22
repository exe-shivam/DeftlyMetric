// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestRBACPermissionsAndEscalation(t *testing.T) {
	if !HasPermission(RoleViewer, PermDashboardRead) {
		t.Fatal("viewer should read dashboards")
	}
	if HasPermission(RoleViewer, PermMetricWrite) {
		t.Fatal("viewer must not write metrics")
	}
	if !HasPermission(RoleAnalyst, PermMetricWrite) {
		t.Fatal("analyst should write metrics")
	}
	if HasPermission(RoleAnalyst, PermConnectorManage) {
		t.Fatal("analyst must not manage connectors")
	}
	if !HasPermission(RoleAdmin, PermAuditRead) {
		t.Fatal("admin should read audit logs")
	}
	if HasPermission(RoleAdmin, PermMemberRole) {
		t.Fatal("admin must not reassign roles")
	}
	if !HasPermission(RoleOwner, PermMemberRole) {
		t.Fatal("owner should reassign roles")
	}
	if CanAssignRole(RoleAdmin, RoleAnalyst, RoleAdmin) {
		t.Fatal("admin must not promote analyst to admin")
	}
	if CanAssignRole(RoleOwner, RoleOwner, RoleAdmin) {
		t.Fatal("owner role must not be demoted via CanAssignRole")
	}
	if !CanAssignRole(RoleOwner, RoleAdmin, RoleAnalyst) {
		t.Fatal("owner should demote admin to analyst")
	}
	if err := RequirePermission(RoleViewer, PermEmbedManage); err == nil {
		t.Fatal("expected error for unauthorized permission")
	}
}
