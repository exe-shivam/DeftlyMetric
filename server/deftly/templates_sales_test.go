// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"strings"
	"testing"
)

func TestSalesTemplatesValid(t *testing.T) {
	tpls := SalesTemplates()
	if len(tpls) < 2 {
		t.Fatalf("expected at least 2 sales templates, got %d", len(tpls))
	}
	for _, tpl := range tpls {
		if tpl.ID == "" || tpl.SampleSQL == "" || !strings.Contains(tpl.QuerySQL, "::LABEL") {
			t.Fatalf("invalid template: %+v", tpl)
		}
	}
}
