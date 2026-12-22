// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// MetricVersionSnapshot is an immutable recorded revision of a metric definition.
type MetricVersionSnapshot struct {
	MetricID   string
	Version    int
	Digest     string
	RecordedBy string
	RecordedAt time.Time
	Definition MetricDefinition
}

// MetricVersionHistory maintains append-only version history with rollback support.
type MetricVersionHistory struct {
	mu      sync.RWMutex
	history map[string][]MetricVersionSnapshot
}

// NewMetricVersionHistory creates an empty MetricVersionHistory.
func NewMetricVersionHistory() *MetricVersionHistory {
	return &MetricVersionHistory{history: make(map[string][]MetricVersionSnapshot)}
}

func digestMetric(def MetricDefinition) string {
	raw := fmt.Sprintf("%s|%s|%s|%s|%s", def.ID, def.Name, def.Description, def.Expression, def.Format)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// Record appends an immutable snapshot for def.
func (h *MetricVersionHistory) Record(def MetricDefinition, actorID string) MetricVersionSnapshot {
	h.mu.Lock()
	defer h.mu.Unlock()
	list := h.history[def.ID]
	nextVer := len(list) + 1
	def.Version = nextVer
	snap := MetricVersionSnapshot{
		MetricID:   def.ID,
		Version:    nextVer,
		Digest:     digestMetric(def),
		RecordedBy: actorID,
		RecordedAt: time.Now().UTC(),
		Definition: def,
	}
	h.history[def.ID] = append(list, snap)
	return snap
}

// Rollback creates a new version copying targetVersion's definition.
func (h *MetricVersionHistory) Rollback(metricID string, targetVersion int, actorID string) (MetricVersionSnapshot, error) {
	h.mu.RLock()
	list := h.history[metricID]
	var found *MetricVersionSnapshot
	for i := range list {
		if list[i].Version == targetVersion {
			s := list[i]
			found = &s
			break
		}
	}
	h.mu.RUnlock()
	if found == nil {
		return MetricVersionSnapshot{}, fmt.Errorf("version %d not found for metric %q", targetVersion, metricID)
	}
	return h.Record(found.Definition, actorID), nil
}
