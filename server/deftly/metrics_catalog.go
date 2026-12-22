// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// MetricDefinition represents a reusable governed KPI/metric entry.
type MetricDefinition struct {
	ID           string
	WorkspaceID  string
	Name         string
	Description  string
	Expression   string
	Format       string // currency, percent, number, duration
	OwnerID      string
	Dependencies []string
	Version      int
	UpdatedAt    time.Time
}

// MetricCatalog stores reusable metrics scoped by workspace.
type MetricCatalog struct {
	mu      sync.RWMutex
	metrics map[string]map[string]MetricDefinition // workspaceID -> metricID -> def
}

// NewMetricCatalog returns an empty MetricCatalog.
func NewMetricCatalog() *MetricCatalog {
	return &MetricCatalog{metrics: make(map[string]map[string]MetricDefinition)}
}

// Upsert validates and stores a metric definition inside workspaceID.
func (c *MetricCatalog) Upsert(def MetricDefinition) (MetricDefinition, error) {
	if err := ValidateMetricDefinition(def); err != nil {
		return MetricDefinition{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.metrics[def.WorkspaceID] == nil {
		c.metrics[def.WorkspaceID] = make(map[string]MetricDefinition)
	}
	prev, exists := c.metrics[def.WorkspaceID][def.ID]
	if exists {
		def.Version = prev.Version + 1
	} else {
		def.Version = 1
	}
	def.UpdatedAt = time.Now().UTC()
	c.metrics[def.WorkspaceID][def.ID] = def
	return def, nil
}

// Get retrieves a metric from workspaceID.
func (c *MetricCatalog) Get(workspaceID, metricID string) (MetricDefinition, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	m, ok := c.metrics[workspaceID][metricID]
	return m, ok
}

// Search lists metrics matching query within workspaceID.
func (c *MetricCatalog) Search(workspaceID, query string) []MetricDefinition {
	c.mu.RLock()
	defer c.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]MetricDefinition, 0)
	for _, m := range c.metrics[workspaceID] {
		if q == "" || strings.Contains(strings.ToLower(m.Name), q) || strings.Contains(strings.ToLower(m.Description), q) {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Delete removes a metric only if no other metric in the workspace depends on it.
func (c *MetricCatalog) Delete(workspaceID, metricID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, other := range c.metrics[workspaceID] {
		if other.ID == metricID {
			continue
		}
		for _, dep := range other.Dependencies {
			if dep == metricID {
				return fmt.Errorf("cannot delete metric %q: referenced by %q", metricID, other.ID)
			}
		}
	}
	delete(c.metrics[workspaceID], metricID)
	return nil
}
