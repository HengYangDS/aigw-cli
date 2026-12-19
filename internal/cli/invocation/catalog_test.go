package invocation

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"aigw-cli/internal/clients"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"
)

type canceledRequestDoer func(*http.Request) (*http.Response, error)

func (do canceledRequestDoer) Do(request *http.Request) (*http.Response, error) { return do(request) }

// A catalog check that its context ends fails with that cancellation even
// when every catalog request fails with it.
func TestCheckCatalogReturnsTheContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	cfg := domain.NewConfig(clients.Admission())
	cfg.Providers["gateway"] = domain.Provider{Label: "Gateway", Endpoints: domain.Endpoints{Anthropic: "https://gateway.test"}}
	tokens := secret.NewMemoryStore()
	if err := tokens.Set("gateway", "token"); err != nil {
		t.Fatal(err)
	}
	runtime := Context{Secrets: tokens, HTTP: canceledRequestDoer(func(request *http.Request) (*http.Response, error) {
		return nil, request.Context().Err()
	})}
	err := CheckCatalog(ctx, runtime, cfg, domain.NewModelRef("gateway", "gpt-test"), CatalogCommands{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CheckCatalog error = %v, want context.Canceled", err)
	}
}
