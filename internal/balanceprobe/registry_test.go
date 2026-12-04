package balanceprobe_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"aigw-cli/internal/balanceprobe"
	"aigw-cli/internal/balanceprobe/diagnostic"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret/probe"
)

func TestUnknownDiagnosticProviderIsRejectedAtExecutionNotConfiguration(t *testing.T) {
	providerAccount := domain.Provider{
		ID:           "future",
		Label:        "Future Gateway",
		BalanceProbe: &domain.BalanceProbe{Kind: "future-provider", BaseURL: "https://diagnostics.example.test"},
	}
	if balanceprobe.Supports(providerAccount.BalanceProbe.Kind) {
		t.Fatal("an unbundled provider must not report support")
	}
	_, err := balanceprobe.Probe(context.Background(), nil, providerAccount, "api-token", diagnostic.Credential{SystemToken: "platform-token", UserID: "1"})
	if err == nil || !strings.Contains(err.Error(), "not included in this AIGW build") {
		t.Fatalf("error = %v", err)
	}
}

func TestBundledProbesAreExplicitlyRegisteredWithWhatTheyRead(t *testing.T) {
	for kind, want := range map[string]diagnostic.Reads{"dmxapi": {UserID: true, Token: true}, "aihubmix": {}} {
		reads, ok := balanceprobe.Reads(kind)
		if !balanceprobe.Supports(kind) || !ok || reads != want {
			t.Fatalf("%s: supported %t, reads %#v (%t)", kind, balanceprobe.Supports(kind), reads, ok)
		}
	}
	if _, ok := balanceprobe.Reads("future-provider"); ok {
		t.Fatal("an unbundled probe reported what it reads")
	}
}

func TestProbeRequiresBalanceProbeConfiguration(t *testing.T) {
	_, err := balanceprobe.Probe(context.Background(), nil, domain.Provider{ID: "no-probe"}, "api-token", diagnostic.Credential{})
	if err == nil || !strings.Contains(err.Error(), "no exact diagnostic provider") {
		t.Fatalf("error = %v", err)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) Do(req *http.Request) (*http.Response, error) { return f(req) }

func TestProbeDispatchesToDMXAPI(t *testing.T) {
	var paths []string
	client := roundTrip(func(req *http.Request) (*http.Response, error) {
		paths = append(paths, req.URL.Path)
		if req.Header.Get("Authorization") != "Bearer platform-token" {
			t.Fatal("diagnostic dispatch lost its platform credential")
		}
		body := `{"success":true,"data":{"quota":6250000}}`
		if req.URL.Path == "/api/token/search" {
			body = `{"success":true,"data":{"items":[{"key":"abcd**********wxyz","name":"Selected Token","status":1,"remain_quota":2500000}]}}`
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	providerAccount := domain.Provider{
		ID:           "dmx",
		BalanceProbe: &domain.BalanceProbe{Kind: "dmxapi", BaseURL: "https://diagnostic.test"},
	}
	report, err := balanceprobe.Probe(t.Context(), probe.Sender{Client: client}, providerAccount, "sk-abcd-middle-wxyz", diagnostic.Credential{SystemToken: "platform-token"})
	if err != nil || report.AccountBalance != 12.5 || report.Token == nil || report.Token.Remaining != 5 || report.Token.Name != "Selected Token" || report.Token.Status != "enabled" {
		t.Fatalf("dispatched diagnostic = %#v, %v", report, err)
	}
	if strings.Join(paths, ",") != "/api/user/self,/api/token/search" {
		t.Fatalf("diagnostic request sequence = %v", paths)
	}
}
