// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"errors"
	"strings"
	"time"
)

// SSOClaims represents validated identity claims returned from an OIDC/SSO provider.
type SSOClaims struct {
	Issuer        string
	Audience      string
	Subject       string
	Email         string
	EmailVerified bool
	Nonce         string
	ExpiresAt     time.Time
}

// SSOPolicy defines allowed issuer, audience, and optional email-domain restrictions.
type SSOPolicy struct {
	AllowedIssuer  string
	ClientID       string
	AllowedDomains []string
}

// ValidateSSOClaims verifies issuer, audience, expiration, nonce, and domain allowlist.
func ValidateSSOClaims(claims SSOClaims, policy SSOPolicy, expectedNonce string, now time.Time) error {
	if claims.Issuer == "" || claims.Issuer != policy.AllowedIssuer {
		return errors.New("sso issuer mismatch")
	}
	if claims.Audience == "" || claims.Audience != policy.ClientID {
		return errors.New("sso audience mismatch")
	}
	if !claims.EmailVerified {
		return errors.New("sso email must be verified")
	}
	if claims.ExpiresAt.Before(now) {
		return errors.New("sso token is expired")
	}
	if expectedNonce != "" && !ConstantTimeTokenEqual(claims.Nonce, expectedNonce) {
		return errors.New("sso nonce mismatch")
	}
	if len(policy.AllowedDomains) > 0 {
		parts := strings.SplitN(strings.ToLower(strings.TrimSpace(claims.Email)), "@", 2)
		if len(parts) != 2 {
			return errors.New("invalid sso email")
		}
		domain := parts[1]
		allowed := false
		for _, d := range policy.AllowedDomains {
			if strings.EqualFold(strings.TrimSpace(d), domain) {
				allowed = true
				break
			}
		}
		if !allowed {
			return errors.New("sso email domain is not allowed")
		}
	}
	return nil
}
