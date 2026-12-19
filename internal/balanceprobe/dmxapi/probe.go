// Package dmxapi implements the explicitly selected DMXAPI diagnostic
// provider. It has no role in AIGW's default setup, routing, or token model.
package dmxapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"aigw-cli/internal/balanceprobe/diagnostic"
	"aigw-cli/internal/domain"
)

// Kind is the stable manifest identifier for the bundled DMXAPI diagnostic.
const Kind = "dmxapi"

// Reads is what the probe reads beside its balance token: the user ID that
// DMXAPI's account API takes, and the provider's Token, which the probe finds
// among the account's Tokens.
var Reads = diagnostic.Reads{UserID: true, Token: true}

const (
	// quotaPerDollar is the number of DMXAPI quota units in one dollar.
	quotaPerDollar = 500000
	tokenPageSize  = 100
	tokenPageLimit = 100
)

// Probe obtains and classifies DMXAPI account diagnostics without changing provider or AIGW state.
func Probe(ctx context.Context, sender diagnostic.Sender, providerAccount domain.Provider, apiToken string, auth diagnostic.Credential) (diagnostic.Report, error) {
	if providerAccount.BalanceProbe == nil || providerAccount.BalanceProbe.Kind != Kind {
		return diagnostic.Report{}, fmt.Errorf("DMXAPI diagnostic provider is not configured")
	}
	base := strings.TrimRight(providerAccount.BalanceProbe.BaseURL, "/")
	req, err := newRequest(ctx, base+"/api/user/self", auth)
	if err != nil {
		return diagnostic.Report{}, err
	}
	quota, err := diagnostic.AccountQuota(sender, req, "DMXAPI", []string{auth.SystemToken, auth.UserID})
	if err != nil {
		return diagnostic.Report{}, err
	}
	balance := float64(quota) / quotaPerDollar
	items, err := fetchTokens(ctx, sender, base, auth)
	if err != nil {
		return diagnostic.Report{}, err
	}
	masked := maskedToken(apiToken)
	for _, token := range items {
		if token.Key != masked {
			continue
		}
		status := "disabled"
		if token.Status == 1 {
			status = "enabled"
		}
		return diagnostic.Report{
			AccountBalance: balance,
			Token: &diagnostic.TokenReport{
				Name: token.Name, Status: status,
				Used:           float64(token.UsedQuota) / quotaPerDollar,
				Remaining:      float64(token.RemainQuota) / quotaPerDollar,
				UnlimitedQuota: token.UnlimitedQuota,
				RemainingCount: token.RemainCount,
				UnlimitedCount: token.UnlimitedCount,
			},
		}, nil
	}
	return diagnostic.Report{AccountBalance: balance}, fmt.Errorf("%w at DMXAPI", diagnostic.ErrTokenNotListed)
}

type token struct {
	Name           string `json:"name"`
	Key            string `json:"key"`
	Status         int    `json:"status"`
	UsedQuota      int64  `json:"used_quota"`
	RemainQuota    int64  `json:"remain_quota"`
	UnlimitedQuota bool   `json:"unlimited_quota"`
	RemainCount    int64  `json:"remain_count"`
	UnlimitedCount bool   `json:"unlimited_count"`
}

func fetchTokens(ctx context.Context, sender diagnostic.Sender, base string, auth diagnostic.Credential) ([]token, error) {
	items := []token{}
	for page := 1; page <= tokenPageLimit; page++ {
		endpoint := fmt.Sprintf("%s/api/token/search?page=%d&page_size=%d", base, page, tokenPageSize)
		var payload struct {
			Success bool `json:"success"`
			Data    struct {
				Items    []token `json:"items"`
				PageSize int     `json:"page_size"`
			} `json:"data"`
			Message string `json:"message"`
		}
		if err := getJSON(ctx, sender, endpoint, auth, &payload); err != nil {
			return nil, err
		}
		if !payload.Success {
			return nil, &diagnostic.RefusedError{Text: "DMXAPI token query failed: " + domain.Redact(payload.Message, auth.SystemToken, auth.UserID)}
		}
		items = append(items, payload.Data.Items...)
		// A server may cap page_size below the requested size; the page is
		// the last one only when it holds fewer items than the size the
		// server reports, or the requested size when it reports none.
		size := payload.Data.PageSize
		if size <= 0 {
			size = tokenPageSize
		}
		if len(payload.Data.Items) < size {
			return items, nil
		}
	}
	return nil, fmt.Errorf("DMXAPI token search is incomplete after %d pages; %w", tokenPageLimit, diagnostic.ErrSearchIncomplete)
}

// newRequest is a DMXAPI platform API request, which takes the balance token
// as a bearer token and the user ID in two headers.
func newRequest(ctx context.Context, endpoint string, auth diagnostic.Credential) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+auth.SystemToken)
	req.Header.Set("Rix-Api-User", auth.UserID)
	req.Header.Set("Dmx-Api-User", auth.UserID)
	return req, nil
}

func getJSON(ctx context.Context, sender diagnostic.Sender, endpoint string, auth diagnostic.Credential, target any) error {
	req, err := newRequest(ctx, endpoint, auth)
	if err != nil {
		return err
	}
	return diagnostic.GetJSON(sender, req, "DMXAPI", []string{auth.SystemToken, auth.UserID}, target)
}

func maskedToken(value string) string {
	value = strings.TrimPrefix(strings.TrimSpace(value), "sk-")
	if decoded, err := url.QueryUnescape(value); err == nil {
		value = decoded
	}
	if len(value) < 8 {
		return value
	}
	return value[:4] + strings.Repeat("*", 10) + value[len(value)-4:]
}
