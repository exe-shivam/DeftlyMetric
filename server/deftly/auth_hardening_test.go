// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestAuthHardeningControls(t *testing.T) {
	if !ConstantTimeTokenEqual("tok_abc", "tok_abc") {
		t.Fatal("identical tokens must match")
	}
	if ConstantTimeTokenEqual("tok_abc", "tok_abd") {
		t.Fatal("different tokens must fail")
	}
	if ClampSessionTTL(time.Second) != 5*time.Minute {
		t.Fatal("expected min TTL clamp")
	}
	if ClampSessionTTL(90*24*time.Hour) != 30*24*time.Hour {
		t.Fatal("expected max TTL clamp")
	}

	lim := NewSlidingWindowLimiter(2, time.Minute)
	now := time.Now()
	if ok, rem := lim.Allow("ip1", now); !ok || rem != 1 {
		t.Fatalf("expected allow/1, got %v/%d", ok, rem)
	}
	if ok, rem := lim.Allow("ip1", now.Add(time.Second)); !ok || rem != 0 {
		t.Fatalf("expected allow/0, got %v/%d", ok, rem)
	}
	if ok, _ := lim.Allow("ip1", now.Add(2*time.Second)); ok {
		t.Fatal("expected third attempt to be rate-limited")
	}
	if ok, _ := lim.Allow("ip1", now.Add(2*time.Minute)); !ok {
		t.Fatal("expected attempt after window to succeed")
	}
}
