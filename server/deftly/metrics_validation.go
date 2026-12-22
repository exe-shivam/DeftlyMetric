// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var metricIDRE = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)
var allowedMetricFormats = map[string]bool{
	"currency": true,
	"percent":  true,
	"number":   true,
	"duration": true,
	"":         true,
}
var forbiddenMetricExprRE = regexp.MustCompile(`(?i)(;|--|\bDROP\b|\bDELETE\b|\bINSERT\b|\bUPDATE\b|\bALTER\b|\bATTACH\b|\bCOPY\b)`)

// ValidateMetricDefinition enforces safe identifiers, ownership, format, and read-only expressions.
func ValidateMetricDefinition(def MetricDefinition) error {
	if !metricIDRE.MatchString(def.ID) {
		return fmt.Errorf("invalid metric id %q: must match ^[a-z][a-z0-9_]{1,63}$", def.ID)
	}
	if strings.TrimSpace(def.WorkspaceID) == "" {
		return errors.New("metric workspace_id is required")
	}
	if len(strings.TrimSpace(def.Name)) < 2 {
		return errors.New("metric name must be at least 2 characters")
	}
	if strings.TrimSpace(def.OwnerID) == "" {
		return errors.New("metric owner_id is required")
	}
	if strings.TrimSpace(def.Expression) == "" {
		return errors.New("metric expression is required")
	}
	if forbiddenMetricExprRE.MatchString(def.Expression) {
		return errors.New("metric expression contains disallowed SQL keyword or terminator")
	}
	if !allowedMetricFormats[strings.ToLower(def.Format)] {
		return fmt.Errorf("unsupported metric format %q", def.Format)
	}
	for _, dep := range def.Dependencies {
		if dep == def.ID {
			return fmt.Errorf("metric %q cannot depend on itself", def.ID)
		}
	}
	return nil
}
