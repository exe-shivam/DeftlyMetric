// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"fmt"
	"regexp"
	"strings"
)

var tenantIDRE = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{1,63}$`)

// TenantContext carries validated tenant and workspace identifiers for RLS enforcement.
type TenantContext struct {
	OrgID       string
	WorkspaceID string
	UserID      string
}

// Validate checks that all tenant identifiers match safe character rules.
func (tc TenantContext) Validate() error {
	if !tenantIDRE.MatchString(tc.OrgID) {
		return fmt.Errorf("invalid org id %q", tc.OrgID)
	}
	if !tenantIDRE.MatchString(tc.WorkspaceID) {
		return fmt.Errorf("invalid workspace id %q", tc.WorkspaceID)
	}
	if !tenantIDRE.MatchString(tc.UserID) {
		return fmt.Errorf("invalid user id %q", tc.UserID)
	}
	return nil
}

// PostgresRLSSessionVars returns PostgreSQL SET LOCAL variable mappings safe for Shaper RLS.
func (tc TenantContext) PostgresRLSSessionVars(prefix string) (map[string]string, error) {
	if err := tc.Validate(); err != nil {
		return nil, err
	}
	cleanPrefix := strings.ToLower(strings.TrimSpace(prefix))
	if cleanPrefix == "" {
		cleanPrefix = "deftlymetric"
	}
	if !regexp.MustCompile(`^[a-z_][a-z0-9_]{0,31}$`).MatchString(cleanPrefix) {
		return nil, fmt.Errorf("invalid prefix %q", prefix)
	}
	return map[string]string{
		cleanPrefix + ".org_id":       tc.OrgID,
		cleanPrefix + ".workspace_id": tc.WorkspaceID,
		cleanPrefix + ".user_id":      tc.UserID,
	}, nil
}

// AssertSameTenant fails closed when a resource belongs to a different tenant or workspace.
func AssertSameTenant(actor TenantContext, resourceOrgID, resourceWorkspaceID string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if actor.OrgID != resourceOrgID || actor.WorkspaceID != resourceWorkspaceID {
		return fmt.Errorf("cross-tenant access denied")
	}
	return nil
}
