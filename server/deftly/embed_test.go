// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestValidateEmbedRequest(t *testing.T) {
	policy := EmbedPolicy{
		TenantID:          "t_acme",
		AllowedDashboards: []string{"dash-sales", "dash-rev"},
		MaxTTL:            time.Hour,
		PrimaryColor:      "#2563eb",
		HideBranding:      true,
	}
	if err := ValidateEmbedRequest(policy, "t_acme", "dash-sales", 30*time.Minute); err != nil {
		t.Fatalf("expected valid embed request: %v", err)
	}
	if err := ValidateEmbedRequest(policy, "t_other", "dash-sales", 30*time.Minute); err == nil {
		t.Fatal("expected tenant mismatch rejection")
	}
	if err := ValidateEmbedRequest(policy, "t_acme", "dash-admin", 30*time.Minute); err == nil {
		t.Fatal("expected dashboard allowlist rejection")
	}
	if err := ValidateEmbedRequest(policy, "t_acme", "dash-sales", 2*time.Hour); err == nil {
		t.Fatal("expected TTL exceeded rejection")
	}
}
