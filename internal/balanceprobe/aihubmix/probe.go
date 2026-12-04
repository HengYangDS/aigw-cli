// Package aihubmix implements the explicitly selected AIHubMix balance probe.
// It reads the account balance from the account API that AIHubMix documents
// and reports no Token quota, because the account's key list carries no key by
// which to find AIGW's Token. It has no role in AIGW's default setup, routing,
// or token model.
package aihubmix

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"aigw-cli/internal/balanceprobe/diagnostic"
	"aigw-cli/internal/domain"
)

// Kind is the stable manifest identifier for the bundled AIHubMix diagnostic.
const Kind = "aihubmix"

// Reads is what the probe reads beside its balance token, the account's
// system access token: nothing.
var Reads = diagnostic.Reads{}

// quotaPerDollar is the number of AIHubMix quota units in one dollar, the
// quota_per_unit of its /api/status.
const quotaPerDollar = 500000

// Probe reads the AIHubMix account balance without changing provider or AIGW
// state. AIHubMix takes the system access token as the whole Authorization
// header, without a scheme or a user header.
func Probe(ctx context.Context, sender diagnostic.Sender, providerAccount domain.Provider, _ string, auth diagnostic.Credential) (diagnostic.Report, error) {
	if providerAccount.BalanceProbe == nil || providerAccount.BalanceProbe.Kind != Kind {
		return diagnostic.Report{}, fmt.Errorf("AIHubMix diagnostic provider is not configured")
	}
	endpoint := strings.TrimRight(providerAccount.BalanceProbe.BaseURL, "/") + "/api/user/self"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return diagnostic.Report{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", auth.SystemToken)
	var user struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Quota int64 `json:"quota"`
		} `json:"data"`
	}
	if err := diagnostic.GetJSON(sender, req, "AIHubMix", []string{auth.SystemToken}, &user); err != nil {
		return diagnostic.Report{}, err
	}
	if !user.Success {
		return diagnostic.Report{}, &diagnostic.RefusedError{Text: "AIHubMix balance query failed: " + domain.Redact(user.Message, auth.SystemToken)}
	}
	return diagnostic.Report{AccountBalance: float64(user.Data.Quota) / quotaPerDollar}, nil
}
