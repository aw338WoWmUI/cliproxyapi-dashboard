package main

import (
	"encoding/json"
	"testing"
)

func TestPeriodGroups(t *testing.T) {
	for _, c := range []struct {
		raw    string
		n      int
		remain float64
		reset  string
	}{
		{`{"billingCycleEnd":"1796926618000","planUsage":{"autoPercentUsed":0.006,"apiPercentUsed":100}}`, 2, .99994, "2026-12-10T18:16:58Z"},
		{`{"planUsage":{"totalPercentUsed":0}}`, 1, 1, ""},
		{`{"planUsage":{"remaining":2,"limit":8}}`, 1, .25, ""},
		{`{"planUsage":{}}`, 0, 0, ""},
	} {
		var p periodUsage
		if err := json.Unmarshal([]byte(c.raw), &p); err != nil {
			t.Fatal(err)
		}
		got, err := groupsForPeriod(p)
		if len(got) != c.n || (err != nil) != (c.n == 0) {
			t.Fatalf("groups %+v, err %v", got, err)
		}
		if c.n > 0 && (got[0].Buckets[0].Remaining != c.remain || got[0].Buckets[0].Reset != c.reset) {
			t.Errorf("unexpected %+v", got)
		}
	}
}
