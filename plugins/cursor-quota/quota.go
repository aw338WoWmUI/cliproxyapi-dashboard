package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
)

const usageEndpoint = "https://api2.cursor.sh/aiserver.v1.DashboardService/GetCurrentPeriodUsage"

var client = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type rpcError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type envelope struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *rpcError       `json:"error,omitempty"`
}

type periodUsage struct {
	BillingCycleEnd json.Number `json:"billingCycleEnd"`
	Plan            struct {
		Auto      *float64 `json:"autoPercentUsed"`
		API       *float64 `json:"apiPercentUsed"`
		Total     *float64 `json:"totalPercentUsed"`
		Remaining *float64 `json:"remaining"`
		Limit     *float64 `json:"limit"`
	} `json:"planUsage"`
}
type bucket struct {
	Window    string  `json:"window"`
	Remaining float64 `json:"remainingFraction"`
	Reset     string  `json:"resetTime,omitempty"`
}
type group struct {
	Label   string   `json:"displayName"`
	Buckets []bucket `json:"buckets"`
}

func groupsForPeriod(p periodUsage) ([]group, error) {
	var groups []group
	reset := ""
	if ms, err := p.BillingCycleEnd.Int64(); err == nil && ms > 0 && ms < 253402300800000 {
		reset = time.UnixMilli(ms).UTC().Format(time.RFC3339)
	}
	add := func(label, window string, pct *float64) {
		if pct == nil || *pct < 0 || math.IsNaN(*pct) || math.IsInf(*pct, 0) {
			return
		}
		groups = append(groups, group{label, []bucket{{window, math.Max(0, 1-*pct/100), reset}}})
	}
	add("Cursor Models", "cursor-models", p.Plan.Auto)
	add("Other Models", "other-models", p.Plan.API)
	if len(groups) == 0 {
		add("Included usage", "included", p.Plan.Total)
	}
	if len(groups) == 0 && p.Plan.Remaining != nil && p.Plan.Limit != nil && *p.Plan.Limit > 0 && *p.Plan.Remaining >= 0 && *p.Plan.Remaining <= *p.Plan.Limit {
		used := 100 * (1 - *p.Plan.Remaining / *p.Plan.Limit)
		add("Included usage", "included", &used)
	}
	if len(groups) == 0 {
		return nil, errors.New("Cursor did not report a subscription quota for this account")
	}
	return groups, nil
}

func fetchQuota(raw []byte) (any, error) {
	var request struct {
		Provider string `json:"provider"`
		Storage  []byte `json:"storage_json"`
	}
	var credential struct {
		Type   string `json:"type"`
		Access string `json:"access_token"`
	}
	if json.Unmarshal(raw, &request) != nil || request.Provider != "cursor" || json.Unmarshal(request.Storage, &credential) != nil || credential.Type != "cursor" || credential.Access == "" {
		return nil, errors.New("current Cursor OAuth credential unavailable")
	}
	req, err := http.NewRequest(http.MethodPost, usageEndpoint, strings.NewReader("{}"))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+credential.Access)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	r, err := client.Do(req)
	if err != nil {
		return nil, errors.New("Grok Build usage service unreachable")
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		if r.StatusCode == http.StatusUnauthorized {
			return nil, errors.New("Grok Build usage service returned HTTP 401; credential expired or signed out, sign in again")
		}
		return nil, fmt.Errorf("Grok Build usage service returned HTTP %d", r.StatusCode)
	}
	var p periodUsage
	if err = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&p); err != nil {
		return nil, errors.New("invalid Cursor usage response")
	}
	groups, err := groupsForPeriod(p)
	if err != nil {
		return nil, err
	}
	return map[string]any{"groups": groups}, nil
}
func dispatch(method string, raw []byte) (any, error) {
	switch method {
	case "plugin.register", "plugin.reconfigure":
		return map[string]any{"schema_version": 6, "metadata": map[string]string{"Name": "cursor-quota", "Version": "0.1.1", "Author": "Local deployment", "GitHubRepository": "https://github.com/aw338WoWmUI/cliproxyapi-dashboard"}, "capabilities": map[string]bool{"quota_provider": true}}, nil
	case "plugin.quiesce", "plugin.shutdown":
		return struct{}{}, nil
	case "quota.identifier":
		return map[string]string{"identifier": "cursor"}, nil
	case "quota.describe":
		return map[string]any{"display_name": "Cursor", "supported_providers": []string{"cursor"}, "supports_reset": false}, nil
	case "quota.fetch":
		return fetchQuota(raw)
	default:
		return nil, errors.New("unsupported Cursor quota operation")
	}
}
func main() {}
