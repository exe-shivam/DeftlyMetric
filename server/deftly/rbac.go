// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "fmt"

// WorkspaceRole represents a user's role within a DeftlyMetric workspace.
type WorkspaceRole string

const (
	RoleOwner   WorkspaceRole = "owner"
	RoleAdmin   WorkspaceRole = "admin"
	RoleAnalyst WorkspaceRole = "analyst"
	RoleViewer  WorkspaceRole = "viewer"
)

// Permission represents an action gated by workspace RBAC.
type Permission string

const (
	PermDashboardRead   Permission = "dashboard:read"
	PermDashboardWrite  Permission = "dashboard:write"
	PermMetricRead      Permission = "metric:read"
	PermMetricWrite     Permission = "metric:write"
	PermMetricApprove   Permission = "metric:approve"
	PermConnectorManage Permission = "connector:manage"
	PermEmbedManage     Permission = "embed:manage"
	PermMemberInvite    Permission = "member:invite"
	PermMemberRemove    Permission = "member:remove"
	PermMemberRole      Permission = "member:role"
	PermAuditRead       Permission = "audit:read"
	PermWorkspaceConfig Permission = "workspace:config"
)

var roleRank = map[WorkspaceRole]int{
	RoleViewer:  1,
	RoleAnalyst: 2,
	RoleAdmin:   3,
	RoleOwner:   4,
}

var permissionMinRole = map[Permission]WorkspaceRole{
	PermDashboardRead:   RoleViewer,
	PermMetricRead:      RoleViewer,
	PermDashboardWrite:  RoleAnalyst,
	PermMetricWrite:     RoleAnalyst,
	PermMetricApprove:   RoleAdmin,
	PermConnectorManage: RoleAdmin,
	PermEmbedManage:     RoleAdmin,
	PermMemberInvite:    RoleAdmin,
	PermMemberRemove:    RoleAdmin,
	PermAuditRead:       RoleAdmin,
	PermWorkspaceConfig: RoleAdmin,
	PermMemberRole:      RoleOwner,
}

// HasPermission returns true when role satisfies the minimum required rank for perm.
func HasPermission(role WorkspaceRole, perm Permission) bool {
	minRole, ok := permissionMinRole[perm]
	if !ok {
		return false
	}
	return roleRank[role] >= roleRank[minRole]
}

// CanAssignRole enforces privilege-escalation protection on role updates.
func CanAssignRole(actor, currentTarget, nextRole WorkspaceRole) bool {
	if _, ok := roleRank[nextRole]; !ok {
		return false
	}
	if currentTarget == RoleOwner || nextRole == RoleOwner {
		return false
	}
	if actor == RoleOwner {
		return true
	}
	if actor == RoleAdmin {
		return currentTarget != RoleAdmin && nextRole != RoleAdmin
	}
	return false
}

// RequirePermission returns an error if role cannot perform perm.
func RequirePermission(role WorkspaceRole, perm Permission) error {
	if !HasPermission(role, perm) {
		return fmt.Errorf("role %q is not permitted to perform %q", role, perm)
	}
	return nil
}
