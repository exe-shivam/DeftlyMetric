// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestQueryPerfAndCacheKey(t *testing.T) {
	s := SummarizeQueryPerf([]time.Duration{
		50 * time.Millisecond,
		100 * time.Millisecond,
		200 * time.Millisecond,
		2 * time.Second,
	}, time.Second)
	if s.TotalQueries != 4 || s.SlowQueries != 1 || s.P95 != 2*time.Second {
		t.Fatalf("unexpected perf summary: %+v", s)
	}
	k1 := QueryCacheKey("ws_1", "SELECT  1  FROM  orders", "{}")
	k2 := QueryCacheKey("ws_1", "SELECT 1 FROM orders", "{}")
	k3 := QueryCacheKey("ws_2", "SELECT 1 FROM orders", "{}")
	if k1 != k2 {
		t.Fatal("whitespace-normalized queries should share cache key")
	}
	if k1 == k3 {
		t.Fatal("different workspaces must not share cache key")
	}
}
