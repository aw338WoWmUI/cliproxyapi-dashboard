package main

import (
	"strings"
	"testing"
	"time"
)

func TestSubscriptionQuota(t *testing.T) {
	const end = "2026-12-05T21:25:44Z"
	for _, tt := range []struct {
		body, label, reset string
		remaining          float64
	}{
		{`{"config":{"currentPeriod":{"type":"USAGE_PERIOD_TYPE_WEEKLY","end":"2026-12-05T21:25:44Z"},"onDemandCap":{"val":0}}}`, "Weekly credits", end, -1},
		{`{"config":{"currentPeriod":{"type":"USAGE_PERIOD_TYPE_WEEKLY","end":"2026-12-05T21:25:44Z"},"creditUsagePercent":0}}`, "Weekly credits", end, 1},
		{`{"config":{"monthlyLimit":{"val":800},"billingPeriodEnd":"2026-12-05T21:25:44Z"}}`, "Monthly credits", end, -1},
		{`{"config":{"creditUsagePercent":25,"used":{"val":80},"monthlyLimit":{"val":100},"currentPeriod":{"type":"USAGE_PERIOD_TYPE_MONTHLY"}}}`, "Monthly credits", "", 0.75},
		{`{"config":{"monthlyLimit":{"val":800},"used":{"val":200},"billingPeriodEnd":"2026-12-05T21:25:44Z"}}`, "Monthly credits", end, 0.75},
		{`{"config":{"creditUsagePercent":120,"onDemandCap":{"val":50}}}`, "Included credits", "", 0},
		{`{"config":{}}`, "", "", 0},
		{`{"config":{"onDemandCap":{"val":1000}}}`, "", "", 0},
		{`{"config":{"currentPeriod":{}}}`, "", "", 0},
		{`{"config":{"currentPeriod":{"end":"broken"}}}`, "", "", 0},
		{`{"error":"upstream error"}`, "", "", 0},
	} {
		result, err := readBilling(strings.NewReader(tt.body))
		if tt.label == "" {
			if err == nil {
				t.Fatalf("accepted missing billing data: %s", tt.body)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if tt.remaining == -1 {
			reset, err := time.Parse(time.RFC3339, tt.reset)
			if err != nil || len(result.Groups) != 0 || len(result.Summary) != 1 || result.Summary[0].Value != reset.UnixMilli() || result.Summary[0].Label != tt.label {
				t.Fatalf("unexpected unknown quota %+v", result)
			}
			continue
		}
		if len(result.Groups) != 1 {
			t.Fatalf("expected one quota group, got %+v", result)
		}
		g := result.Groups[0]
		if g.Label != tt.label || len(g.Buckets) != 1 || g.Buckets[0].Remaining != tt.remaining || g.Buckets[0].Reset != tt.reset {
			t.Errorf("input %s: got %+v, error %v", tt.body, g, err)
		}
	}
}
