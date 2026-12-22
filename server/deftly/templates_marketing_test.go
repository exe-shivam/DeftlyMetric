// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"strings"
	"testing"
)

func TestMarketingTemplatesValid(t *testing.T) {
	tpls := MarketingTemplates()
	if len(tpls) == 0 {
		t.Fatal("expected marketing templates")
	}
	for _, tpl := range tpls {
		if tpl.Category != "marketing" || !strings.Contains(tpl.QuerySQL, "::LABEL") {
			t.Fatalf("invalid marketing template: %+v", tpl)
		}
	}
}
