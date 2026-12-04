// Package balanceprobe contains the explicitly bundled balance probes: the
// provider-native diagnostics that report a provider's balance and Token
// quota. It stays outside AIGW's provider, model and client core: a provider
// may declare a balance probe that a given build does not include, while every
// ordinary command and check keeps working.
package balanceprobe

import (
	"context"
	"fmt"

	"aigw-cli/internal/balanceprobe/aihubmix"
	"aigw-cli/internal/balanceprobe/diagnostic"
	"aigw-cli/internal/balanceprobe/dmxapi"
	"aigw-cli/internal/domain"
)

type probeFunc func(context.Context, diagnostic.Sender, domain.Provider, string, diagnostic.Credential) (diagnostic.Report, error)

// implementation is a bundled probe with what it reads beside its balance
// token.
type implementation struct {
	probe probeFunc
	reads diagnostic.Reads
}

var registry = map[string]implementation{
	dmxapi.Kind:   {probe: dmxapi.Probe, reads: dmxapi.Reads},
	aihubmix.Kind: {probe: aihubmix.Probe, reads: aihubmix.Reads},
}

// Supports reports whether this AIGW build has an explicit native diagnostic
// integration for kind. Unknown kinds remain valid manifest data; only their
// exact provider-native diagnostic command is unavailable.
func Supports(kind string) bool {
	_, ok := registry[kind]
	return ok
}

// Reads returns what the probe of kind reads beside its balance token, and
// whether this AIGW build includes that probe. A build without it cannot tell
// what the probe reads.
func Reads(kind string) (diagnostic.Reads, bool) {
	implementation, ok := registry[kind]
	return implementation.reads, ok
}

// Probe dispatches an optional account diagnostic to the provider adapter declared by the account.
func Probe(ctx context.Context, sender diagnostic.Sender, providerAccount domain.Provider, apiToken string, auth diagnostic.Credential) (diagnostic.Report, error) {
	if providerAccount.BalanceProbe == nil {
		return diagnostic.Report{}, fmt.Errorf("provider %q has no exact diagnostic provider", providerAccount.ID)
	}
	implementation, ok := registry[providerAccount.BalanceProbe.Kind]
	if !ok {
		return diagnostic.Report{}, fmt.Errorf("exact diagnostics provider %q is not included in this AIGW build", providerAccount.BalanceProbe.Kind)
	}
	return implementation.probe(ctx, sender, providerAccount, apiToken, auth)
}
