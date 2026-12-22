// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"path/filepath"
	"regexp"
	"strings"
)

var exportControlRE = regexp.MustCompile(`[\x00-\x1f\x7f]+`)

// SanitizeExportFilename prevents path traversal and control-char attacks in export downloads.
func SanitizeExportFilename(raw string) string {
	cleaned := exportControlRE.ReplaceAllString(raw, "")
	cleaned = strings.ReplaceAll(cleaned, `\`, "/")
	base := strings.TrimSpace(filepath.Base(cleaned))
	base = strings.Trim(base, ".")
	if base == "" {
		return "export"
	}
	if len(base) > 120 {
		return base[:120]
	}
	return base
}

// NeutralizeCSVCell prefixes spreadsheet formula characters to stop CSV injection.
func NeutralizeCSVCell(value string) string {
	if value == "" {
		return ""
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	default:
		return value
	}
}
