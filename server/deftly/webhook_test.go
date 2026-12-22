// SPDX-License-Identifier: MPL-2.0
// Copyright 2026 Deftly Solutions

package deftly

import "testing"

func TestWebhookSignatureAndReplayGuard(t *testing.T) {
	secret := "whsec_deftlymetric_test"
	body := []byte(`{"event":"report.failed"}`)
	ts := int64(1700000000)
	sig := SignWebhook(secret, ts, body)

	if !VerifyWebhook(secret, ts, sig, body, ts+60, 300) {
		t.Fatal("expected valid fresh webhook")
	}
	if VerifyWebhook(secret, ts, sig, body, ts+301, 300) {
		t.Fatal("expected replay rejection")
	}
	if VerifyWebhook(secret, ts, sig, []byte(`{"event":"tampered"}`), ts+10, 300) {
		t.Fatal("expected tamper rejection")
	}
}
