// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"strings"
	"testing"
	"time"
)

func TestValidateSQLBudgetAndSafety(t *testing.T) {
	b := DefaultQueryBudget()
	if err := ValidateSQLBudget("SELECT count(*) FROM orders", b); err != nil {
		t.Fatalf("expected valid SQL: %v", err)
	}
	if err := ValidateSQLBudget("SELECT read_text('/etc/passwd')", b); err == nil {
		t.Fatal("expected read_text rejection")
	}
	if err := ValidateSQLBudget("SELECT getenv('AWS_SECRET_ACCESS_KEY')", b); err == nil {
		t.Fatal("expected getenv rejection")
	}
	if err := ValidateSQLBudget(strings.Repeat("a", b.MaxLengthBytes+1), b); err == nil {
		t.Fatal("expected max length rejection")
	}
	if d := ClampQueryTimeout(10*time.Minute, b); d != b.MaxTimeout {
		t.Fatalf("expected timeout clamp %v, got %v", b.MaxTimeout, d)
	}
}
