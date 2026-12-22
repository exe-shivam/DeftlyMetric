// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

// InventoryTemplates provides Inventory, E-commerce, and Customer Retention BI templates.
func InventoryTemplates() []DashboardTemplate {
	return []DashboardTemplate{
		{
			ID:          "inventory-stock-health",
			Category:    "inventory",
			Title:       "Inventory Stock Health & Reorder Alerts",
			Description: "Flags low-stock SKUs based on days of cover and reorder thresholds.",
			SampleSQL: `CREATE OR REPLACE TEMP TABLE inventory_skus AS
SELECT * FROM (VALUES
  ('SKU-101', 'Wireless Mouse', 14, 25, 4.0),
  ('SKU-102', 'USB-C Dock', 120, 40, 3.0),
  ('SKU-103', 'Mechanical Keyboard', 8, 20, 2.5)
) t(sku, product_name, on_hand, reorder_point, daily_velocity);`,
			QuerySQL: `SELECT 'Low Stock SKUs'::LABEL;
SELECT sku, product_name, on_hand, reorder_point, ROUND(on_hand / NULLIF(daily_velocity, 0), 1) AS days_of_cover
FROM inventory_skus WHERE on_hand < reorder_point ORDER BY days_of_cover ASC;`,
		},
		{
			ID:          "ecommerce-customer-retention",
			Category:    "ecommerce",
			Title:       "E-commerce Repeat Purchase Retention",
			Description: "Measures repeat customer percentage across monthly cohorts.",
			SampleSQL: `CREATE OR REPLACE TEMP TABLE ecom_orders AS
SELECT * FROM (VALUES
  ('c1', DATE '2026-09-01', 120.0),
  ('c1', DATE '2026-10-01', 95.0),
  ('c2', DATE '2026-09-01', 80.0),
  ('c3', DATE '2026-10-01', 210.0)
) t(customer_id, order_month, order_total);`,
			QuerySQL: `SELECT 'Repeat Customer Rate'::LABEL;
SELECT ROUND(COUNT(*) FILTER (WHERE orders > 1) * 100.0 / NULLIF(COUNT(*), 0), 1)::VALUE
FROM (SELECT customer_id, COUNT(*) AS orders FROM ecom_orders GROUP BY customer_id);`,
		},
	}
}
