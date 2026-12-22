// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"strings"
	"testing"
)

func TestFinanceTemplatesValid(t *testing.T) {
	tpls := FinanceTemplates()
	if len(tpls) == 0 {
		t.Fatal("expected finance templates")
	}
	for _, tpl := range tpls {
		if tpl.Category != "finance" || !strings.Contains(tpl.QuerySQL, "::VALUE") {
			t.Fatalf("invalid finance template: %+v", tpl)
		}
	}
}
