// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

// MarketingTemplates provides Marketing Funnel and Channel Attribution templates.
func MarketingTemplates() []DashboardTemplate {
	return []DashboardTemplate{
		{
			ID:          "marketing-channel-roas",
			Category:    "marketing",
			Title:       "Marketing Channel ROAS & CAC",
			Description: "Tracks spend, conversions, attributed revenue, and ROAS by channel.",
			SampleSQL: `CREATE OR REPLACE TEMP TABLE marketing_spend AS
SELECT * FROM (VALUES
  (DATE '2026-11-01', 'organic', 0.0, 42, 16800.0),
  (DATE '2026-11-01', 'paid_search', 3200.0, 28, 12600.0),
  (DATE '2026-11-01', 'paid_social', 1800.0, 14, 4900.0)
) t(week_start, channel, spend, conversions, revenue);`,
			QuerySQL: `SELECT 'Channel ROAS'::LABEL;
SELECT channel, spend, conversions, revenue, ROUND(revenue / NULLIF(spend, 0), 2) AS roas
FROM marketing_spend ORDER BY revenue DESC;`,
		},
	}
}
