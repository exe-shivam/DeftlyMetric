// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestConnectorPolicyAndSSRFGuard(t *testing.T) {
	c := ClampConnectorPolicy(ConnectorConfig{Timeout: 500 * time.Second, MaxRetries: 20})
	if c.Timeout != 60*time.Second || c.MaxRetries != 5 {
		t.Fatalf("unexpected clamp: %+v", c)
	}
	if err := ValidateConnectorEndpoint("http", "https://api.stripe.com/v1"); err != nil {
		t.Fatalf("expected valid endpoint: %v", err)
	}
	for _, bad := range []string{
		"http://api.example.com",
		"https://127.0.0.1/data",
		"https://169.254.169.254/latest/meta-data",
		"https://10.0.0.8/internal",
		"https://user:pass@api.example.com",
		"https://localhost/api",
	} {
		if err := ValidateConnectorEndpoint("http", bad); err == nil {
			t.Fatalf("expected SSRF rejection for %q", bad)
		}
	}
}
