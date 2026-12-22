// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"strings"
	"testing"
)

func TestInventoryAndEcommerceTemplatesValid(t *testing.T) {
	tpls := InventoryTemplates()
	if len(tpls) < 2 {
		t.Fatalf("expected at least 2 templates, got %d", len(tpls))
	}
	for _, tpl := range tpls {
		if tpl.SampleSQL == "" || !strings.Contains(tpl.QuerySQL, "::LABEL") {
			t.Fatalf("invalid template: %+v", tpl)
		}
	}
}
