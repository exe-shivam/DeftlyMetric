// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestMetricCatalogCRUDAndDependencyProtection(t *testing.T) {
	cat := NewMetricCatalog()
	rev, err := cat.Upsert(MetricDefinition{
		ID:          "mrr",
		WorkspaceID: "ws_1",
		Name:        "Monthly Recurring Revenue",
		Description: "Active subscription revenue normalized monthly",
		Expression:  "SUM(amount_cents) / 100.0",
		Format:      "currency",
		OwnerID:     "u-fin",
	})
	if err != nil || rev.Version != 1 {
		t.Fatalf("unexpected upsert result: %+v err=%v", rev, err)
	}
	if _, err := cat.Upsert(MetricDefinition{
		ID:           "arr",
		WorkspaceID:  "ws_1",
		Name:         "Annual Recurring Revenue",
		Expression:   "mrr * 12",
		Format:       "currency",
		OwnerID:      "u-fin",
		Dependencies: []string{"mrr"},
	}); err != nil {
		t.Fatalf("arr upsert failed: %v", err)
	}
	if err := cat.Delete("ws_1", "mrr"); err == nil {
		t.Fatal("expected delete failure while arr depends on mrr")
	}
	if got := cat.Search("ws_1", "recurring"); len(got) != 2 {
		t.Fatalf("expected 2 search hits, got %d", len(got))
	}
	if _, ok := cat.Get("ws_2", "mrr"); ok {
		t.Fatal("metric must not leak across workspaces")
	}
}
