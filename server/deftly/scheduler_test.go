// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"testing"
	"time"
)

func TestReportScheduleValidationAndBackoff(t *testing.T) {
	ok := ReportSchedule{
		ID:          "sch_1",
		DashboardID: "dash_1",
		Format:      "pdf",
		CronExpr:    "0 9 * * 1",
		Recipients:  []string{"ops@deftly.dev"},
	}
	if err := ValidateReportSchedule(ok); err != nil {
		t.Fatalf("expected valid schedule: %v", err)
	}
	badCron := ok
	badCron.CronExpr = "invalid"
	if err := ValidateReportSchedule(badCron); err == nil {
		t.Fatal("expected cron rejection")
	}
	if d := ReportRetryBackoff(1, time.Second, 10*time.Second); d != time.Second {
		t.Fatalf("unexpected backoff: %v", d)
	}
	if d := ReportRetryBackoff(5, time.Second, 10*time.Second); d != 10*time.Second {
		t.Fatalf("expected capped backoff 10s, got %v", d)
	}
}
