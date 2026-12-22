// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestEvaluateAlertWithCooldown(t *testing.T) {
	now := time.Now()
	rule := AlertRule{ID: "a1", MetricID: "churn_rate", Operator: "gt", Threshold: 5.0, Cooldown: 30 * time.Minute}
	if !EvaluateAlert(rule, 6.2, now) {
		t.Fatal("expected alert to fire")
	}
	if EvaluateAlert(rule, 4.1, now) {
		t.Fatal("expected alert not to fire below threshold")
	}
	rule.LastFired = now
	if EvaluateAlert(rule, 8.0, now.Add(5*time.Minute)) {
		t.Fatal("expected cooldown suppression")
	}
	if !EvaluateAlert(rule, 8.0, now.Add(31*time.Minute)) {
		t.Fatal("expected alert to fire after cooldown")
	}
}
