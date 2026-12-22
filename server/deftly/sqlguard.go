// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// QueryBudget bounds SQL size, row count, and execution time to prevent resource exhaustion.
type QueryBudget struct {
	MaxLengthBytes int
	MaxRows        int
	MaxTimeout     time.Duration
}

// DefaultQueryBudget returns conservative query limits for interactive BI workloads.
func DefaultQueryBudget() QueryBudget {
	return QueryBudget{
		MaxLengthBytes: 64 * 1024,
		MaxRows:        100_000,
		MaxTimeout:     30 * time.Second,
	}
}

var blockedDuckDBFuncRE = regexp.MustCompile(`(?i)\b(read_blob|read_text|getenv|system|shell|pragma_database_list|install\s+|load\s+|copy\s+.*to\s+)\b`)

// ValidateSQLBudget checks query size and flags dangerous file/OS functions in untrusted queries.
func ValidateSQLBudget(query string, budget QueryBudget) error {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return errors.New("query cannot be empty")
	}
	if budget.MaxLengthBytes > 0 && len(trimmed) > budget.MaxLengthBytes {
		return fmt.Errorf("query exceeds max length (%d > %d bytes)", len(trimmed), budget.MaxLengthBytes)
	}
	if match := blockedDuckDBFuncRE.FindString(trimmed); match != "" {
		return fmt.Errorf("disallowed SQL directive or function %q", strings.TrimSpace(match))
	}
	return nil
}

// ClampQueryTimeout clamps requested query timeout to (1s..budget.MaxTimeout).
func ClampQueryTimeout(requested time.Duration, budget QueryBudget) time.Duration {
	maxT := budget.MaxTimeout
	if maxT <= 0 {
		maxT = 30 * time.Second
	}
	if requested < time.Second {
		return time.Second
	}
	if requested > maxT {
		return maxT
	}
	return requested
}
