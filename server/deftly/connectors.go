// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"errors"
	"net"
	"net/url"
	"strings"
	"time"
)

// ConnectorConfig defines validated connection parameters and retry/timeout policy.
type ConnectorConfig struct {
	ID         string
	Name       string
	Kind       string // postgres, duckdb, http, s3, motherduck
	Endpoint   string
	Timeout    time.Duration
	MaxRetries int
}

// ClampConnectorPolicy enforces safe timeout (1s..60s) and retry (0..5) limits.
func ClampConnectorPolicy(cfg ConnectorConfig) ConnectorConfig {
	if cfg.Timeout < time.Second {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.Timeout > 60*time.Second {
		cfg.Timeout = 60 * time.Second
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	if cfg.MaxRetries > 5 {
		cfg.MaxRetries = 5
	}
	return cfg
}

// ValidateConnectorEndpoint blocks non-HTTPS HTTP connectors and private/loopback/metadata IPs (SSRF defense).
func ValidateConnectorEndpoint(kind, rawURL string) error {
	if strings.EqualFold(kind, "duckdb") {
		return nil
	}
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return errors.New("invalid connector endpoint URL")
	}
	if u.Scheme != "https" && !strings.EqualFold(kind, "postgres") {
		return errors.New("connector endpoint must use https scheme")
	}
	if u.User != nil {
		return errors.New("embedded credentials in connector URL are forbidden; use credential vault")
	}
	host := strings.ToLower(strings.Trim(u.Hostname(), "[]"))
	if host == "" || host == "localhost" || host == "metadata.google.internal" || host == "metadata" {
		return errors.New("connector host is forbidden")
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
			return errors.New("connector target IP is in a forbidden private/reserved range")
		}
	}
	return nil
}
