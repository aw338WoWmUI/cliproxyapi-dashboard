package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type rateObservation struct {
	at      time.Time
	metrics []resetMetric
}

var observations = struct {
	sync.Mutex
	byAccount map[string]rateObservation
}{byAccount: make(map[string]rateObservation)}

// Keep only numeric upstream limits. Usage events can also contain sensitive headers.
func observeRates(raw []byte) {
	var event struct {
		Provider, AuthIndex, Model string
		RequestedAt                time.Time
		ResponseHeaders            http.Header
	}
	if json.Unmarshal(raw, &event) != nil || event.Provider != "xai" || event.AuthIndex == "" || event.Model == "" || event.RequestedAt.IsZero() {
		return
	}
	sample := rateObservation{at: event.RequestedAt}
	for _, unit := range []string{"requests", "tokens"} {
		cap, e1 := strconv.ParseInt(event.ResponseHeaders.Get("X-Ratelimit-Limit-"+unit), 10, 64)
		remaining, e2 := strconv.ParseInt(event.ResponseHeaders.Get("X-Ratelimit-Remaining-"+unit), 10, 64)
		if e1 != nil || e2 != nil || cap <= 0 || remaining < 0 || remaining > cap {
			continue
		}
		sample.metrics = append(sample.metrics,
			resetMetric{Key: "rate-" + unit + "-limit", Label: event.Model, Value: cap, Unit: unit},
			resetMetric{Key: "rate-" + unit + "-remaining", Label: event.Model, Value: remaining, Unit: unit})
	}
	if len(sample.metrics) == 0 {
		return
	}
	sample.metrics = append(sample.metrics, resetMetric{Key: "rate-observed-at", Label: event.Model, Value: sample.at.UnixMilli(), Unit: "ms"})
	observations.Lock()
	defer observations.Unlock()
	if sample.at.After(observations.byAccount[event.AuthIndex].at) {
		observations.byAccount[event.AuthIndex] = sample
	}
}

func observedRates(account string) []resetMetric {
	observations.Lock()
	defer observations.Unlock()
	return observations.byAccount[account].metrics
}
