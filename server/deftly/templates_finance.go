// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

// FinanceTemplates provides Finance and SaaS Subscription BI templates.
func FinanceTemplates() []DashboardTemplate {
	return []DashboardTemplate{
		{
			ID:          "saas-mrr-arr",
			Category:    "finance",
			Title:       "SaaS MRR, ARR & Churn",
			Description: "Monthly recurring revenue, annualized run-rate, and net revenue trend.",
			SampleSQL: `CREATE OR REPLACE TEMP TABLE saas_subscriptions AS
SELECT * FROM (VALUES
  (DATE '2026-09-01', 'active', 12000.0),
  (DATE '2026-10-01', 'active', 14200.0),
  (DATE '2026-11-01', 'active', 16800.0),
  (DATE '2026-11-01', 'churned', 900.0)
) t(month, status, mrr_amount);`,
			QuerySQL: `SELECT 'Active MRR Trend'::LABEL;
SELECT month::XAXIS, SUM(mrr_amount)::LINECHART FROM saas_subscriptions WHERE status = 'active' GROUP BY ALL ORDER BY ALL;
SELECT 'Current ARR'::LABEL;
SELECT SUM(mrr_amount) * 12::VALUE FROM saas_subscriptions WHERE month = DATE '2026-11-01' AND status = 'active';`,
		},
	}
}
