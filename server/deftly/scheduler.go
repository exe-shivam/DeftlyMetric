// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"errors"
	"math"
	"strings"
	"time"
)

// ReportSchedule describes a scheduled report delivery job.
type ReportSchedule struct {
	ID          string
	DashboardID string
	Format      string // pdf, png, csv, xlsx
	CronExpr    string
	Recipients  []string
	MaxRetries  int
}

var validExportFormats = map[string]bool{"pdf": true, "png": true, "csv": true, "xlsx": true}

// ValidateReportSchedule checks format, cron field count, and recipient list.
func ValidateReportSchedule(s ReportSchedule) error {
	if strings.TrimSpace(s.DashboardID) == "" {
		return errors.New("schedule dashboard_id is required")
	}
	if !validExportFormats[strings.ToLower(s.Format)] {
		return errors.New("unsupported report format")
	}
	if len(strings.Fields(s.CronExpr)) != 5 {
		return errors.New("cron expression must have 5 fields")
	}
	if len(s.Recipients) == 0 {
		return errors.New("at least one recipient is required")
	}
	return nil
}

// ReportRetryBackoff returns bounded exponential retry delay for failed deliveries.
func ReportRetryBackoff(attempt int, base, maxDelay time.Duration) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	mult := math.Pow(2, float64(attempt-1))
	delay := time.Duration(float64(base) * mult)
	if delay > maxDelay || delay < 0 {
		return maxDelay
	}
	return delay
}
