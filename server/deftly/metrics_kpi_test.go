// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestResolveMetricOrderAndCycles(t *testing.T) {
	order, err := ResolveMetricOrder([]MetricDefinition{
		{ID: "arpu", Dependencies: []string{"mrr", "customers"}},
		{ID: "arr", Dependencies: []string{"mrr"}},
		{ID: "mrr"},
		{ID: "customers"},
	})
	if err != nil || len(order) != 4 {
		t.Fatalf("unexpected order=%v err=%v", order, err)
	}
	if _, err := ResolveMetricOrder([]MetricDefinition{
		{ID: "a", Dependencies: []string{"b"}},
		{ID: "b", Dependencies: []string{"a"}},
	}); err == nil {
		t.Fatal("expected cycle error")
	}
	if _, err := ResolveMetricOrder([]MetricDefinition{
		{ID: "a", Dependencies: []string{"missing"}},
	}); err == nil {
		t.Fatal("expected unknown dependency error")
	}
}
