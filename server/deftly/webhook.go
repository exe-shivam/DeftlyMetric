// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
)

// SignWebhook computes HMAC-SHA256 over "<timestamp>.<rawBody>".
func SignWebhook(secret string, timestampSec int64, rawBody []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = fmt.Fprintf(mac, "%d.", timestampSec)
	mac.Write(rawBody)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhook verifies signature and enforces replay tolerance (default 300s).
func VerifyWebhook(secret string, timestampSec int64, sigHex string, rawBody []byte, nowSec, toleranceSec int64) bool {
	if secret == "" || sigHex == "" {
		return false
	}
	if toleranceSec <= 0 {
		toleranceSec = 300
	}
	if math.Abs(float64(nowSec-timestampSec)) > float64(toleranceSec) {
		return false
	}
	expected := SignWebhook(secret, timestampSec, rawBody)
	return hmac.Equal([]byte(sigHex), []byte(expected))
}
