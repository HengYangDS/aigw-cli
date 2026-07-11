package manifest_test

import (
	"testing"

	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/domain"
	"72d117bbdaaf7366ef5f75fc834431a6.fa8959d31beb4d00460d46cac131ef37.private-peer.invalid/internal/manifest"
)

func TestMigrateLegacyV2PreservesProxyEndpointAndCompactsRoutes(t *testing.T) {
	raw := []byte(`{
  "version": 2,
  "profiles": {
    "dmx": {
      "label": "DMXAPI",
      "base_url": "https://www.dmxapi.cn/v1",
      "adapters": {
        "claude": {"base_url": "https://www.dmxapi.cn"},
        "codex": {"base_url": "https://www.dmxapi.cn/v1"}
      },
      "proxy": {"codex_responses": true, "url": "http://127.0.0.1:8791/v1"}
    }
  },
  "routes": {"default": "dmx", "claude": "dmx", "codex": "dmx"}
}`)
	cfg, err := manifest.MigrateLegacyV2(raw)
	if err != nil {
		t.Fatal(err)
	}
	account := cfg.Accounts["dmx"]
	if account.Endpoints.OpenAIResponses != "https://www.dmxapi.cn/v1" || account.Endpoints.Anthropic != "https://www.dmxapi.cn" {
		t.Fatalf("account = %#v", account)
	}
	if cfg.Profiles["dmx"].Account != "dmx" {
		t.Fatalf("runtime profile = %#v", cfg.Profiles["dmx"])
	}
	if cfg.Routes.Default != "dmx" || len(cfg.Routes.Overrides) != 0 {
		t.Fatalf("routes = %#v", cfg.Routes)
	}
	if _, ok := cfg.Adapters[domain.ClientClaude]; ok {
		t.Fatalf("legacy adapter state must not be trusted: %#v", cfg.Adapters)
	}
}
