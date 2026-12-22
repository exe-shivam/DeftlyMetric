// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"sort"
	"strings"
	"time"
)

// QueryPerfSummary aggregates execution latency percentiles and slow-query counts.
type QueryPerfSummary struct {
	TotalQueries int
	SlowQueries  int
	P50          time.Duration
	P95          time.Duration
}

// SummarizeQueryPerf calculates p50, p95, and slow query count relative to slowThreshold.
func SummarizeQueryPerf(durations []time.Duration, slowThreshold time.Duration) QueryPerfSummary {
	n := len(durations)
	if n == 0 {
		return QueryPerfSummary{}
	}
	sorted := make([]time.Duration, n)
	copy(sorted, durations)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	slow := 0
	for _, d := range sorted {
		if slowThreshold > 0 && d >= slowThreshold {
			slow++
		}
	}
	pct := func(p float64) time.Duration {
		idx := int(math.Ceil(p/100*float64(n))) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= n {
			idx = n - 1
		}
		return sorted[idx]
	}
	return QueryPerfSummary{
		TotalQueries: n,
		SlowQueries:  slow,
		P50:          pct(50),
		P95:          pct(95),
	}
}

// QueryCacheKey computes a tenant-scoped deterministic cache key for a SQL query and params.
func QueryCacheKey(workspaceID, sqlText, paramsJSON string) string {
	norm := strings.Join(strings.Fields(sqlText), " ")
	sum := sha256.Sum256([]byte(workspaceID + "\x00" + norm + "\x00" + paramsJSON))
	return hex.EncodeToString(sum[:])
}
