// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestTenantIsolationAndRLSVars(t *testing.T) {
	tc := TenantContext{OrgID: "org_1", WorkspaceID: "ws_1", UserID: "usr_1"}
	vars, err := tc.PostgresRLSSessionVars("deftly")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vars["deftly.workspace_id"] != "ws_1" {
		t.Fatalf("unexpected workspace var: %v", vars)
	}
	if err := AssertSameTenant(tc, "org_1", "ws_1"); err != nil {
		t.Fatalf("same tenant should succeed: %v", err)
	}
	if err := AssertSameTenant(tc, "org_1", "ws_2"); err == nil {
		t.Fatal("cross-workspace access must be denied")
	}
	if err := AssertSameTenant(tc, "org_2", "ws_1"); err == nil {
		t.Fatal("cross-org access must be denied")
	}
	bad := TenantContext{OrgID: "org;DROP TABLE", WorkspaceID: "ws_1", UserID: "usr_1"}
	if _, err := bad.PostgresRLSSessionVars("deftly"); err == nil {
		t.Fatal("expected invalid org id rejection")
	}
}
