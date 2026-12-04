package aihubmix_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"aigw-cli/internal/balanceprobe/aihubmix"
	"aigw-cli/internal/balanceprobe/diagnostic"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret/probe"
)

const systemToken = "account-system-token-must-not-leak"

func provider(baseURL string) domain.Provider {
	return domain.Provider{ID: "aihubmix", Label: "AIHubMix", BalanceProbe: &domain.BalanceProbe{Kind: aihubmix.Kind, BaseURL: baseURL}}
}

// serve answers every request with status and body, and records the last
// request.
func serve(t *testing.T, status int, body string) (*httptest.Server, *http.Request) {
	t.Helper()
	seen := &http.Request{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = *r.Clone(r.Context())
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return server, seen
}

func run(t *testing.T, server *httptest.Server, baseURL string) (diagnostic.Report, error) {
	t.Helper()
	return aihubmix.Probe(t.Context(), probe.Sender{Client: server.Client()}, provider(baseURL), "", diagnostic.Credential{SystemToken: systemToken})
}

func TestProbeReportsTheAccountBalanceAndNoTokenQuota(t *testing.T) {
	server, seen := serve(t, http.StatusOK, `{"success":true,"message":"","data":{"quota":6250000,"used_quota":1000000,"request_count":3}}`)
	report, err := run(t, server, server.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	if report.AccountBalance != 12.5 || report.Token != nil {
		t.Fatalf("report = %#v", report)
	}
	if seen.Method != http.MethodGet || seen.URL.Path != "/api/user/self" {
		t.Fatalf("request = %s %s", seen.Method, seen.URL.Path)
	}
	if got := seen.Header.Get("Authorization"); got != systemToken {
		t.Fatalf("Authorization = %q, want the system access token without a scheme", got)
	}
	for _, header := range []string{"New-Api-User", "Rix-Api-User", "Dmx-Api-User"} {
		if seen.Header.Get(header) != "" {
			t.Fatalf("the probe sent the user header %s", header)
		}
	}
}

func TestProbeFailuresKeepTheirKindAndNoToken(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		body   string
		check  func(error) bool
	}{
		{"a refused query", http.StatusOK, `{"success":false,"message":"invalid access token ` + systemToken + `"}`,
			func(err error) bool { _, ok := errors.AsType[*diagnostic.RefusedError](err); return ok }},
		{"an unauthorized token", http.StatusUnauthorized, `{"success":false,"message":"token ` + systemToken + ` rejected"}`,
			func(err error) bool {
				status, ok := errors.AsType[*diagnostic.StatusError](err)
				return ok && status.Status == http.StatusUnauthorized
			}},
		{"a response over the limit", http.StatusOK, `{"success":true,"data":{"quota":1},"pad":"` + strings.Repeat("x", 2<<20) + `"}`,
			func(err error) bool { return strings.Contains(err.Error(), "AIHubMix response exceeds") }},
		{"a body that is not JSON", http.StatusOK, `<html>` + systemToken + `</html>`,
			func(err error) bool { return err != nil }},
	} {
		t.Run(test.name, func(t *testing.T) {
			server, _ := serve(t, test.status, test.body)
			report, err := run(t, server, server.URL)
			if err == nil || !test.check(err) {
				t.Fatalf("error = %v (%T)", err, err)
			}
			if strings.Contains(err.Error(), systemToken) || report != (diagnostic.Report{}) {
				t.Fatalf("error = %q, report = %#v", err, report)
			}
		})
	}
}

// An answer that is not the account API's is never a balance of zero, and is
// not a refusal of the credentials; a refusal without a message says so.
func TestProbeRefusesAnswersWithoutTheAccountQuota(t *testing.T) {
	for _, body := range []string{`{"success":true}`, `{"success":true,"data":null}`, `{"success":true,"data":{}}`, `{"data":{"quota":5000000}}`} {
		server, _ := serve(t, http.StatusOK, body)
		report, err := run(t, server, server.URL)
		_, refused := errors.AsType[*diagnostic.RefusedError](err)
		if err == nil || refused || !strings.Contains(err.Error(), "base URL may not be the account API") || report != (diagnostic.Report{}) {
			t.Fatalf("%s: report %#v, error %v", body, report, err)
		}
	}
	server, _ := serve(t, http.StatusOK, `{"success":false,"message":""}`)
	_, err := run(t, server, server.URL)
	if _, refused := errors.AsType[*diagnostic.RefusedError](err); !refused || err.Error() != "AIHubMix balance query failed: no reason given" {
		t.Fatalf("a refusal without a message = %v", err)
	}
}

func TestProbeWithoutAResponseIsUnreachable(t *testing.T) {
	server, _ := serve(t, http.StatusOK, `{}`)
	server.Close()
	_, err := run(t, server, server.URL)
	if _, ok := errors.AsType[*diagnostic.UnreachableError](err); !ok {
		t.Fatalf("error = %v (%T)", err, err)
	}
}

func TestProbeKeepsTheSystemTokenAtTheSelectedEndpoint(t *testing.T) {
	var destinationCalls atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { destinationCalls.Add(1) }))
	defer destination.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destination.URL+r.URL.RequestURI(), http.StatusFound)
	}))
	defer origin.Close()
	_, err := run(t, origin, origin.URL)
	if err == nil || !strings.Contains(err.Error(), "HTTP 302") || destinationCalls.Load() != 0 {
		t.Fatalf("redirect result = %v, destination calls = %d", err, destinationCalls.Load())
	}
}

func TestProbeRequiresAnAIHubMixProbe(t *testing.T) {
	for _, account := range []domain.Provider{{ID: "none"}, {ID: "other", BalanceProbe: &domain.BalanceProbe{Kind: "dmxapi", BaseURL: "https://example.test"}}} {
		if _, err := aihubmix.Probe(t.Context(), nil, account, "", diagnostic.Credential{SystemToken: systemToken}); err == nil || !strings.Contains(err.Error(), "not configured") {
			t.Fatalf("%s: error = %v", account.ID, err)
		}
	}
	if _, err := aihubmix.Probe(t.Context(), nil, provider("://bad"), "", diagnostic.Credential{SystemToken: systemToken}); err == nil {
		t.Fatal("an invalid base URL was accepted")
	}
}
