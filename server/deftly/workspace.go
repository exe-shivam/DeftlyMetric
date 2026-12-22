// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

var slugRE = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{1,46}[a-z0-9])$`)

// Workspace holds organization-scoped workspace settings and ownership.
type Workspace struct {
	ID          string
	OrgID       string
	Name        string
	Slug        string
	AccentColor string
	CreatedAt   time.Time
}

// Invitation tracks a hashed single-use email-bound workspace invite.
type Invitation struct {
	ID          string
	WorkspaceID string
	Email       string
	Role        WorkspaceRole
	TokenHash   string
	ExpiresAt   time.Time
	Accepted    bool
}

// WorkspaceManager provides thread-safe workspace lifecycle and isolation checks.
type WorkspaceManager struct {
	mu          sync.RWMutex
	workspaces  map[string]Workspace
	members     map[string]map[string]WorkspaceRole
	invitations map[string]*Invitation
	dashOwners  map[string]string // dashboardID -> workspaceID
}

// NewWorkspaceManager returns an initialized WorkspaceManager.
func NewWorkspaceManager() *WorkspaceManager {
	return &WorkspaceManager{
		workspaces:  make(map[string]Workspace),
		members:     make(map[string]map[string]WorkspaceRole),
		invitations: make(map[string]*Invitation),
		dashOwners:  make(map[string]string),
	}
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func hashInviteToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// CreateWorkspace creates a new org-scoped workspace owned by ownerID.
func (m *WorkspaceManager) CreateWorkspace(orgID, name, slug, ownerID string) (Workspace, error) {
	cleanSlug := strings.ToLower(strings.TrimSpace(slug))
	if !slugRE.MatchString(cleanSlug) {
		return Workspace{}, fmt.Errorf("invalid workspace slug %q", slug)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ws := range m.workspaces {
		if ws.OrgID == orgID && ws.Slug == cleanSlug {
			return Workspace{}, fmt.Errorf("slug %q already exists in org %q", cleanSlug, orgID)
		}
	}
	ws := Workspace{
		ID:          "ws_" + randomHex(8),
		OrgID:       orgID,
		Name:        strings.TrimSpace(name),
		Slug:        cleanSlug,
		AccentColor: "#2563eb",
		CreatedAt:   time.Now().UTC(),
	}
	m.workspaces[ws.ID] = ws
	m.members[ws.ID] = map[string]WorkspaceRole{ownerID: RoleOwner}
	return ws, nil
}

// CheckAccess verifies membership and permission for userID in workspaceID.
func (m *WorkspaceManager) CheckAccess(workspaceID, userID string, perm Permission) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	role, ok := m.members[workspaceID][userID]
	if !ok {
		return errors.New("access denied: user is not a member of workspace")
	}
	return RequirePermission(role, perm)
}

// Invite creates a single-use hashed invitation bound to email.
func (m *WorkspaceManager) Invite(workspaceID, actorID, email string, role WorkspaceRole, ttl time.Duration) (string, error) {
	if role == RoleOwner {
		return "", errors.New("cannot invite user as owner")
	}
	if err := m.CheckAccess(workspaceID, actorID, PermMemberInvite); err != nil {
		return "", err
	}
	raw := randomHex(24)
	inv := &Invitation{
		ID:          "inv_" + randomHex(8),
		WorkspaceID: workspaceID,
		Email:       strings.ToLower(strings.TrimSpace(email)),
		Role:        role,
		TokenHash:   hashInviteToken(raw),
		ExpiresAt:   time.Now().UTC().Add(ttl),
	}
	m.mu.Lock()
	m.invitations[inv.ID] = inv
	m.mu.Unlock()
	return raw, nil
}

// AcceptInvite validates email binding, expiry, and single-use consumption.
func (m *WorkspaceManager) AcceptInvite(rawToken, userID, userEmail string) (Workspace, error) {
	digest := hashInviteToken(rawToken)
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, inv := range m.invitations {
		if inv.TokenHash != digest {
			continue
		}
		if inv.Accepted || time.Now().UTC().After(inv.ExpiresAt) {
			return Workspace{}, errors.New("invitation is expired or already used")
		}
		if inv.Email != strings.ToLower(strings.TrimSpace(userEmail)) {
			return Workspace{}, errors.New("invitation email does not match user")
		}
		inv.Accepted = true
		m.members[inv.WorkspaceID][userID] = inv.Role
		return m.workspaces[inv.WorkspaceID], nil
	}
	return Workspace{}, errors.New("invitation not found")
}

// RemoveMember removes targetID from workspaceID while protecting the owner.
func (m *WorkspaceManager) RemoveMember(workspaceID, actorID, targetID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	actorRole, ok := m.members[workspaceID][actorID]
	if !ok || !HasPermission(actorRole, PermMemberRemove) {
		return errors.New("access denied: cannot remove member")
	}
	targetRole, exists := m.members[workspaceID][targetID]
	if !exists {
		return errors.New("member not found")
	}
	if targetRole == RoleOwner {
		return errors.New("workspace owner cannot be removed")
	}
	if targetRole == RoleAdmin && actorRole != RoleOwner {
		return errors.New("only owner can remove an admin")
	}
	delete(m.members[workspaceID], targetID)
	return nil
}

// AssignDashboard binds a dashboard ID to an owning workspace.
func (m *WorkspaceManager) AssignDashboard(dashboardID, workspaceID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dashOwners[dashboardID] = workspaceID
}

// CanAccessDashboard prevents cross-workspace dashboard access.
func (m *WorkspaceManager) CanAccessDashboard(dashboardID, userID string, perm Permission) bool {
	m.mu.RLock()
	wsID, ok := m.dashOwners[dashboardID]
	if !ok {
		m.mu.RUnlock()
		return false
	}
	role, isMember := m.members[wsID][userID]
	m.mu.RUnlock()
	return isMember && HasPermission(role, perm)
}
