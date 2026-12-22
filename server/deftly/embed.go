// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"errors"
	"regexp"
	"time"
)

var hexColorRE = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// EmbedPolicy enforces tenant isolation, dashboard allowlisting, TTL bounds, and white-label styling.
type EmbedPolicy struct {
	TenantID          string
	AllowedDashboards []string
	MaxTTL            time.Duration
	PrimaryColor      string
	HideBranding      bool
}

// ValidateEmbedRequest checks that a requested embedded dashboard JWT complies with policy.
func ValidateEmbedRequest(policy EmbedPolicy, tenantID, dashboardID string, ttl time.Duration) error {
	if policy.TenantID == "" || tenantID != policy.TenantID {
		return errors.New("embed tenant mismatch")
	}
	if ttl <= 0 || (policy.MaxTTL > 0 && ttl > policy.MaxTTL) {
		return errors.New("embed token TTL exceeds policy")
	}
	if policy.PrimaryColor != "" && !hexColorRE.MatchString(policy.PrimaryColor) {
		return errors.New("invalid white-label primary color")
	}
	for _, allowed := range policy.AllowedDashboards {
		if allowed == dashboardID {
			return nil
		}
	}
	return errors.New("dashboard is not permitted by embed policy")
}
