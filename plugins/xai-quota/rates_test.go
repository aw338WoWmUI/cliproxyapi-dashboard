package main

import "testing"

func TestOnlyMeasuredHeadersForSelectedAccount(t *testing.T) {
	observeRates([]byte(`{"Provider":"xai","AuthIndex":"test","Model":"grok-4.7","RequestedAt":"2026-12-05T00:00:00Z","ResponseHeaders":{"X-Ratelimit-Limit-Requests":["21"],"X-Ratelimit-Remaining-Requests":["0"],"X-Ratelimit-Limit-Tokens":["1000000"]}}`))
	observeRates([]byte(`{"Provider":"xai","AuthIndex":"test","Model":"grok-4.7","RequestedAt":"2026-12-04T00:00:00Z","ResponseHeaders":{"X-Ratelimit-Limit-Requests":["21"],"X-Ratelimit-Remaining-Requests":["21"]}}`))
	if m := observedRates("test"); len(m) != 3 || m[1].Value != 0 || m[2].Key != "rate-observed-at" {
		t.Fatal(m)
	}
	if len(observedRates("other")) != 0 {
		t.Fatal("cross-account data")
	}
}
