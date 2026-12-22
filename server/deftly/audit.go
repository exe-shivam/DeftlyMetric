// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"strings"
	"sync"
	"time"
)

// AuditEvent is an append-only governance record with redacted sensitive fields.
type AuditEvent struct {
	ID          string
	WorkspaceID string
	ActorID     string
	Action      string
	Target      string
	Details     map[string]any
	CreatedAt   time.Time
}

var sensitiveAuditKeys = map[string]bool{
	"password": true, "secret": true, "token": true, "api_key": true,
	"apikey": true, "authorization": true, "cookie": true, "private_key": true,
}

// RedactAuditDetails recursively masks sensitive keys before storage.
func RedactAuditDetails(in map[string]any) map[string]any {
	if in == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		if sensitiveAuditKeys[strings.ToLower(k)] {
			out[k] = "[REDACTED]"
			continue
		}
		if nested, ok := v.(map[string]any); ok {
			out[k] = RedactAuditDetails(nested)
		} else {
			out[k] = v
		}
	}
	return out
}

// AuditLog stores immutable redacted audit events in memory.
type AuditLog struct {
	mu     sync.RWMutex
	events []AuditEvent
}

// NewAuditLog creates an empty AuditLog.
func NewAuditLog() *AuditLog { return &AuditLog{} }

// Record appends a redacted audit event.
func (l *AuditLog) Record(workspaceID, actorID, action, target string, details map[string]any) AuditEvent {
	ev := AuditEvent{
		ID:          "aud_" + randomHex(8),
		WorkspaceID: workspaceID,
		ActorID:     actorID,
		Action:      action,
		Target:      target,
		Details:     RedactAuditDetails(details),
		CreatedAt:   time.Now().UTC(),
	}
	l.mu.Lock()
	l.events = append(l.events, ev)
	l.mu.Unlock()
	return ev
}

// List returns events scoped to workspaceID.
func (l *AuditLog) List(workspaceID string) []AuditEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]AuditEvent, 0)
	for _, ev := range l.events {
		if ev.WorkspaceID == workspaceID {
			out = append(out, ev)
		}
	}
	return out
}
