// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"time"
)

// AlertRule defines a threshold-based KPI alert with cooldown deduplication.
type AlertRule struct {
	ID         string
	MetricID   string
	Operator   string // gt, lt, gte, lte
	Threshold  float64
	Cooldown   time.Duration
	LastFired  time.Time
}

// EvaluateAlert returns true when value breaches the threshold outside cooldown.
func EvaluateAlert(rule AlertRule, value float64, now time.Time) bool {
	if !rule.LastFired.IsZero() && rule.Cooldown > 0 && now.Sub(rule.LastFired) < rule.Cooldown {
		return false
	}
	switch rule.Operator {
	case "gt":
		return value > rule.Threshold
	case "gte":
		return value >= rule.Threshold
	case "lt":
		return value < rule.Threshold
	case "lte":
		return value <= rule.Threshold
	default:
		return false
	}
}
