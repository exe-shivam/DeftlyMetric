// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "fmt"

// ResolveMetricOrder returns a topological evaluation order for KPIs or an error on cycles.
func ResolveMetricOrder(metrics []MetricDefinition) ([]string, error) {
	known := make(map[string]MetricDefinition, len(metrics))
	inDegree := make(map[string]int, len(metrics))
	dependents := make(map[string][]string, len(metrics))

	for _, m := range metrics {
		known[m.ID] = m
		inDegree[m.ID] = 0
	}
	for _, m := range metrics {
		for _, dep := range m.Dependencies {
			if _, ok := known[dep]; !ok {
				return nil, fmt.Errorf("metric %q depends on unknown metric %q", m.ID, dep)
			}
			inDegree[m.ID]++
			dependents[dep] = append(dependents[dep], m.ID)
		}
	}

	queue := make([]string, 0)
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}

	order := make([]string, 0, len(metrics))
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		order = append(order, cur)
		for _, next := range dependents[cur] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if len(order) != len(metrics) {
		return nil, fmt.Errorf("circular dependency detected in KPI definitions")
	}
	return order, nil
}
