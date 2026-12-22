// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestValidateMetricDefinition(t *testing.T) {
	valid := MetricDefinition{
		ID:          "gross_margin",
		WorkspaceID: "ws_1",
		Name:        "Gross Margin",
		Expression:  "(SUM(revenue) - SUM(cogs)) / NULLIF(SUM(revenue), 0)",
		Format:      "percent",
		OwnerID:     "u-fin",
	}
	if err := ValidateMetricDefinition(valid); err != nil {
		t.Fatalf("expected valid metric: %v", err)
	}
	badSQL := valid
	badSQL.Expression = "SUM(revenue); DROP TABLE orders"
	if err := ValidateMetricDefinition(badSQL); err == nil {
		t.Fatal("expected SQL injection rejection")
	}
	selfDep := valid
	selfDep.Dependencies = []string{"gross_margin"}
	if err := ValidateMetricDefinition(selfDep); err == nil {
		t.Fatal("expected self-dependency rejection")
	}
	badFormat := valid
	badFormat.Format = "bitcoin"
	if err := ValidateMetricDefinition(badFormat); err == nil {
		t.Fatal("expected invalid format rejection")
	}
}
