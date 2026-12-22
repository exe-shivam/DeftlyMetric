// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestExportSanitizationAndCSVNeutralizer(t *testing.T) {
	if got := SanitizeExportFilename("../../etc/passwd\x00"); got != "passwd" {
		t.Fatalf("unexpected filename: %q", got)
	}
	if got := SanitizeExportFilename("..."); got != "export" {
		t.Fatalf("expected fallback name, got %q", got)
	}
	if got := NeutralizeCSVCell("=SUM(A1:A10)"); got != "'=SUM(A1:A10)" {
		t.Fatalf("formula not neutralized: %q", got)
	}
	if got := NeutralizeCSVCell("Revenue"); got != "Revenue" {
		t.Fatalf("normal cell altered: %q", got)
	}
}
