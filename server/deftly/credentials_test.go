// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestCredentialPolicy(t *testing.T) {
	if !IsValidSecretRef("{{secrets.PG_PASSWORD}}") {
		t.Fatal("expected valid secret ref")
	}
	if IsValidSecretRef("raw-secret-123") {
		t.Fatal("expected raw secret rejection")
	}
	now := time.Now()
	if !IsRotationDue(CredentialMetadata{ID: "c1", RotatedAt: now.Add(-100 * 24 * time.Hour), MaxAgeDays: 90}, now) {
		t.Fatal("expected rotation due")
	}
	if IsRotationDue(CredentialMetadata{ID: "c1", RotatedAt: now.Add(-10 * 24 * time.Hour), MaxAgeDays: 90}, now) {
		t.Fatal("rotation should not be due yet")
	}
}
