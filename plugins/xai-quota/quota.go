package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

const usageEndpoint = "https://cli-chat-proxy.grok.com/v1/billing?format=credits"

var client = &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type rpcError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
type envelope struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *rpcError       `json:"error,omitempty"`
}

type cents struct {
	Value int64 `json:"val"`
}

type billingConfig struct {
	CreditUsagePercent *float64 `json:"creditUsagePercent"`
	MonthlyLimit       *cents   `json:"monthlyLimit"`
	Used               cents    `json:"used"`
	CurrentPeriod      struct {
		Type string `json:"type"`
		End  string `json:"end"`
	} `json:"currentPeriod"`
	BillingPeriodEnd string `json:"billingPeriodEnd"`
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

func readBilling(r io.Reader) (group, error) {
	var body struct {
		Config *billingConfig `json:"config"`
	}
	if err := json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&body); err != nil || body.Config == nil {
		return group{}, errors.New("invalid xAI billing response")
	}
	c := body.Config
	reset := ""
	for _, candidate := range []string{c.CurrentPeriod.End, c.BillingPeriodEnd} {
		if t, err := time.Parse(time.RFC3339Nano, candidate); err == nil {
			reset = t.UTC().Format(time.RFC3339Nano)
			break
		}
	}
	label, window := "Included credits", "included"
	switch c.CurrentPeriod.Type {
	case "USAGE_PERIOD_TYPE_WEEKLY":
		label, window = "Weekly credits", "weekly"
	case "USAGE_PERIOD_TYPE_MONTHLY":
		label, window = "Monthly credits", "monthly"
	case "":
		if c.MonthlyLimit != nil && c.MonthlyLimit.Value > 0 {
			label, window = "Monthly credits", "monthly"
		}
	}

	// Grok CLI defaults to zero used when a valid period omits both usage fields.
	var usedPercent float64
	switch {
	case c.CreditUsagePercent != nil:
		usedPercent = *c.CreditUsagePercent
	case c.MonthlyLimit != nil && c.MonthlyLimit.Value > 0:
		usedPercent = float64(c.Used.Value) / float64(c.MonthlyLimit.Value) * 100
	case reset == "":
		return group{}, errors.New("xAI did not return an included quota or billing period")
	}
	remaining := 1 - math.Max(0, math.Min(usedPercent, 100))/100
	return group{Label: label, Buckets: []bucket{{Window: window, Remaining: remaining, Reset: reset}}}, nil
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
	if json.Unmarshal(raw, &request) != nil || request.Provider != "xai" || json.Unmarshal(request.Storage, &credential) != nil || credential.Type != "xai" || credential.Access == "" {
		return nil, errors.New("current xAI OAuth credential unavailable")
	}
	req, err := http.NewRequest(http.MethodGet, usageEndpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+credential.Access)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-XAI-Token-Auth", "xai-grok-cli")
	r, err := client.Do(req)
	if err != nil {
		return nil, errors.New("xAI usage service unreachable")
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("xAI usage service returned HTTP %d", r.StatusCode)
	}
	g, err := readBilling(r.Body)
	if err != nil {
		return nil, err
	}
	return map[string]any{"groups": []group{g}}, nil
}

func dispatch(method string, raw []byte) (any, error) {
	switch method {
	case "plugin.register", "plugin.reconfigure":
		return map[string]any{"schema_version": 6, "metadata": map[string]string{"Name": "xai-quota", "Version": "0.1.0", "Author": "Local deployment", "GitHubRepository": "https://github.com/aw338WoWmUI/cliproxyapi-dashboard"}, "capabilities": map[string]bool{"quota_provider": true}}, nil
	case "plugin.quiesce", "plugin.shutdown":
		return struct{}{}, nil
	case "quota.identifier":
		return map[string]string{"identifier": "xai"}, nil
	case "quota.describe":
		return map[string]any{"display_name": "xAI", "supported_providers": []string{"xai"}, "supports_reset": false}, nil
	case "quota.fetch":
		return fetchQuota(raw)
	default:
		return nil, errors.New("unsupported xAI quota operation")
	}
}

func main() {}
