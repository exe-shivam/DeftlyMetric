// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestValidateSSOClaims(t *testing.T) {
	now := time.Now()
	policy := SSOPolicy{
		AllowedIssuer:  "https://idp.deftly.dev",
		ClientID:       "deftlymetric-web",
		AllowedDomains: []string{"deftly.dev"},
	}
	valid := SSOClaims{
		Issuer:        "https://idp.deftly.dev",
		Audience:      "deftlymetric-web",
		Subject:       "sub-1",
		Email:         "shivam@deftly.dev",
		EmailVerified: true,
		Nonce:         "n123",
		ExpiresAt:     now.Add(10 * time.Minute),
	}
	if err := ValidateSSOClaims(valid, policy, "n123", now); err != nil {
		t.Fatalf("expected valid SSO claims: %v", err)
	}
	badDomain := valid
	badDomain.Email = "user@external.com"
	if err := ValidateSSOClaims(badDomain, policy, "n123", now); err == nil {
		t.Fatal("expected domain rejection")
	}
	badNonce := valid
	badNonce.Nonce = "wrong"
	if err := ValidateSSOClaims(badNonce, policy, "n123", now); err == nil {
		t.Fatal("expected nonce rejection")
	}
	unverified := valid
	unverified.EmailVerified = false
	if err := ValidateSSOClaims(unverified, policy, "n123", now); err == nil {
		t.Fatal("expected unverified email rejection")
	}
}
