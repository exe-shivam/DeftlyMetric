// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestMetricVersionHistoryAndRollback(t *testing.T) {
	h := NewMetricVersionHistory()
	s1 := h.Record(MetricDefinition{
		ID:          "net_rev",
		WorkspaceID: "ws_1",
		Name:        "Net Revenue",
		Expression:  "SUM(total - refunds)",
		Format:      "currency",
		OwnerID:     "u-fin",
	}, "u-fin")
	s2 := h.Record(MetricDefinition{
		ID:          "net_rev",
		WorkspaceID: "ws_1",
		Name:        "Net Revenue",
		Expression:  "SUM(total - refunds - tax)",
		Format:      "currency",
		OwnerID:     "u-fin",
	}, "u-fin")
	if s1.Digest == s2.Digest {
		t.Fatal("distinct expressions must produce distinct digests")
	}
	rb, err := h.Rollback("net_rev", 1, "u-admin")
	if err != nil {
		t.Fatalf("rollback failed: %v", err)
	}
	if rb.Version != 3 || rb.Digest != s1.Digest {
		t.Fatalf("unexpected rollback snapshot: %+v", rb)
	}
	if _, err := h.Rollback("net_rev", 99, "u-admin"); err == nil {
		t.Fatal("expected error for missing version")
	}
}
