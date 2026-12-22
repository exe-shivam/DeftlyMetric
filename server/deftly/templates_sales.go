// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

// DashboardTemplate describes a reusable SQL-first Shaper/DuckDB dashboard template.
type DashboardTemplate struct {
	ID          string
	Category    string
	Title       string
	Description string
	SampleSQL   string
	QuerySQL    string
}

// SalesTemplates provides Sales and Agency Reporting BI templates.
func SalesTemplates() []DashboardTemplate {
	return []DashboardTemplate{
		{
			ID:          "sales-pipeline-overview",
			Category:    "sales",
			Title:       "Sales Pipeline Overview",
			Description: "Weekly closed-won revenue, win rate, and deal stage breakdown.",
			SampleSQL: `CREATE OR REPLACE TEMP TABLE sales_deals AS
SELECT * FROM (VALUES
  ('d1', DATE '2026-11-02', 'won', 'enterprise', 24000.0),
  ('d2', DATE '2026-11-09', 'won', 'smb', 4500.0),
  ('d3', DATE '2026-11-16', 'lost', 'midmarket', 12000.0),
  ('d4', DATE '2026-11-23', 'won', 'midmarket', 15500.0)
) t(deal_id, closed_at, stage, segment, amount);`,
			QuerySQL: `SELECT 'Total Won Revenue'::LABEL;
SELECT COALESCE(SUM(amount), 0) FILTER (WHERE stage = 'won')::VALUE FROM sales_deals;
SELECT 'Weekly Revenue by Segment'::LABEL;
SELECT date_trunc('week', closed_at)::XAXIS, segment::CATEGORY, SUM(amount)::BARCHART_STACKED
FROM sales_deals WHERE stage = 'won' GROUP BY ALL ORDER BY ALL;`,
		},
		{
			ID:          "agency-client-retainer",
			Category:    "agency",
			Title:       "Agency Client Retainer Utilization",
			Description: "Billable hours versus contracted retainer capacity per client.",
			SampleSQL: `CREATE OR REPLACE TEMP TABLE agency_hours AS
SELECT * FROM (VALUES
  ('Acme Corp', 38.0, 40.0),
  ('Northstar', 52.0, 50.0),
  ('Bluefin', 18.0, 30.0)
) t(client, logged_hours, retainer_hours);`,
			QuerySQL: `SELECT 'Client Retainer Utilization'::LABEL;
SELECT client, logged_hours, retainer_hours, ROUND(logged_hours * 100.0 / NULLIF(retainer_hours, 0), 1) AS utilization_pct
FROM agency_hours ORDER BY utilization_pct DESC;`,
		},
	}
}
