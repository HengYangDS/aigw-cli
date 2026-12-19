package diagnostic_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"aigw-cli/internal/balanceprobe/diagnostic"
	"aigw-cli/internal/secret/probe"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) Do(request *http.Request) (*http.Response, error) { return f(request) }

// A refusal whose data field has another shape is still a refusal, not a
// malformed account answer, so its fix points at the credentials.
func TestAccountQuotaReadsSuccessBeforeData(t *testing.T) {
	for _, body := range []string{
		`{"success":false,"message":"invalid token","data":[]}`,
		`{"success":false,"message":"invalid token","data":"none"}`,
	} {
		sender := probe.Sender{Client: roundTrip(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		request, err := http.NewRequest(http.MethodGet, "https://example.test/api/user/self", nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := diagnostic.AccountQuota(sender, request, "DMXAPI", nil); !errors.As(err, new(*diagnostic.RefusedError)) {
			t.Fatalf("body %s: error = %v, want a refusal", body, err)
		}
	}
}

func TestAccountQuotaKeepsMissingQuotaAsAMalformedAnswer(t *testing.T) {
	for _, body := range []string{
		`{"success":true,"data":[]}`,
		`{"success":true,"data":null}`,
		`{"success":true,"data":{}}`,
	} {
		sender := probe.Sender{Client: roundTrip(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		request, err := http.NewRequest(http.MethodGet, "https://example.test/api/user/self", nil)
		if err != nil {
			t.Fatal(err)
		}
		_, err = diagnostic.AccountQuota(sender, request, "DMXAPI", nil)
		if err == nil || errors.As(err, new(*diagnostic.RefusedError)) || !strings.Contains(err.Error(), "without the account's quota") {
			t.Fatalf("body %s: error = %v", body, err)
		}
	}
}
