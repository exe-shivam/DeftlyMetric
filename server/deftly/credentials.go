// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"regexp"
	"strings"
	"time"
)

var secretRefRE = regexp.MustCompile(`^\{\{secrets\.[A-Z][A-Z0-9_]{1,63}\}\}$`)

// CredentialMetadata stores non-secret credential tracking info for rotation alerts.
type CredentialMetadata struct {
	ID         string
	Provider   string
	RotatedAt  time.Time
	MaxAgeDays int
}

// IsValidSecretRef checks that a workflow/connector references a vault secret rather than raw text.
func IsValidSecretRef(ref string) bool {
	return secretRefRE.MatchString(strings.TrimSpace(ref))
}

// IsRotationDue returns true when credential age exceeds MaxAgeDays (default 90).
func IsRotationDue(meta CredentialMetadata, now time.Time) bool {
	if meta.RotatedAt.IsZero() {
		return true
	}
	maxDays := meta.MaxAgeDays
	if maxDays <= 0 {
		maxDays = 90
	}
	return now.Sub(meta.RotatedAt) > time.Duration(maxDays)*24*time.Hour
}
