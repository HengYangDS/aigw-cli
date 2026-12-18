// This file owns the runtime that a selection resolves to and the
// comparisons that a rewrite decision rests on.

package domain

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// Runtime is the resolved, immutable input used to configure or invoke one
// client's selected model.
type Runtime struct {
	RetryPolicy       *RetryPolicy     `json:"retry_policy,omitempty"`
	Model             ModelRef         `json:"model"`
	ModelLabel        string           `json:"model_label"`
	ProviderID        string           `json:"provider"`
	ProviderLabel     string           `json:"provider_label"`
	Client            string           `json:"client"`
	Endpoint          string           `json:"endpoint"`
	UpstreamEndpoint  string           `json:"upstream_endpoint"`
	Protocol          EndpointProtocol `json:"protocol"`
	UpstreamModel     string           `json:"upstream_model,omitempty"`
	FamilyID          string           `json:"family,omitempty"`
	CredentialCommand string           `json:"-"`
	// FamilyVariants maps the family of each of the selection's FamilyModels
	// that serves its family under another ID to that model's ID: the
	// selected model's own ID for its family, and the first in configuration
	// order for any other. A client that knows a vendor's model IDs learns
	// from it which of them the provider serves, and as what.
	FamilyVariants map[string]string `json:"-"`
	// ContextWindow is the selected model's Window, in tokens, for a client
	// that AIGW tells it (ClientSpec.ContextWindow), and zero for any other.
	ContextWindow int `json:"-"`
	// Listed holds the selection's FamilyModels, the selected model first: the
	// models that a client which lists the provider's other models lists. It is
	// no part of the selected route, so Equal leaves it out.
	Listed []ListedModel `json:"-"`
	// Auxiliary is the model that does the client's auxiliary work for this
	// selection, for a client that AIGW gives one (ClientSpec.AuxiliaryModel),
	// and zero for any other.
	Auxiliary AuxiliaryModel `json:"-"`
}

// ListedModel is one model that a client lists for the selection's provider
// and protocol: its ID, its family, its name without the provider's, and its
// Window for a client that AIGW tells it, zero for any other.
type ListedModel struct {
	ID     string
	Family string
	Name   string
	Window int
}

// ModelName is the model's label without the provider's name and its
// separator in front, compared without regard to case: the name that a
// client that already shows the provider gives the model. A label that does
// not begin with the provider's name is the name as it is.
func (runtime Runtime) ModelName() string {
	return withoutProvider(runtime.ModelLabel, Provider{ID: runtime.ProviderID, Label: runtime.ProviderLabel})
}

// withoutProvider is label without provider's name, its label or else its ID,
// and the separator in front, compared without regard to case.
func withoutProvider(label string, provider Provider) string {
	name := provider.Label
	if name == "" {
		name = provider.ID
	}
	prefix := name + " · "
	if len(label) > len(prefix) && strings.EqualFold(label[:len(prefix)], prefix) {
		return label[len(prefix):]
	}
	return label
}

// CredentialProjectionFingerprint hashes the client, provider and upstream
// endpoint. It detects a stale credential command in a client's files; it is
// not a secret or caller authorization.
func (runtime Runtime) CredentialProjectionFingerprint(client string) string {
	endpoint := runtime.UpstreamEndpoint
	if endpoint == "" {
		endpoint = runtime.Endpoint
	}
	return upstreamIdentity(client, runtime.ProviderID, endpoint)
}

func upstreamIdentity(client, providerID, endpoint string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(client+"\x00"+providerID+"\x00"+endpoint)))
}

// SameUpstream compares the provider, endpoint and protocol identity
// independently of model choice, serialized defaults and a client's
// forwarding destination.
func (runtime Runtime) SameUpstream(other Runtime) bool {
	return runtime.Client == other.Client && runtime.Protocol == other.Protocol &&
		runtime.CredentialProjectionFingerprint(runtime.Client) == other.CredentialProjectionFingerprint(other.Client)
}

// Equal reports whether two runtimes resolve the same selected route: every
// field that the route owns, named here so that a field added to Runtime joins
// the comparison only by a decision made here. Listed is not one of them: the
// models that a client lists beside the selection change with the provider's
// other models, which leave the route as it is, and an adapter that lists them
// compares its own listing. FamilyVariants is always a map, so an equal route
// compares equal whether or not it has variants.
func (runtime Runtime) Equal(other Runtime) bool {
	return runtime.Model == other.Model &&
		runtime.ModelLabel == other.ModelLabel &&
		runtime.ProviderID == other.ProviderID &&
		runtime.ProviderLabel == other.ProviderLabel &&
		runtime.Client == other.Client &&
		runtime.Endpoint == other.Endpoint &&
		runtime.UpstreamEndpoint == other.UpstreamEndpoint &&
		runtime.Protocol == other.Protocol &&
		runtime.UpstreamModel == other.UpstreamModel &&
		runtime.FamilyID == other.FamilyID &&
		runtime.CredentialCommand == other.CredentialCommand &&
		runtime.ContextWindow == other.ContextWindow &&
		runtime.Auxiliary == other.Auxiliary &&
		equalFamilyVariants(runtime.FamilyVariants, other.FamilyVariants) &&
		equalRetryPolicy(runtime.RetryPolicy, other.RetryPolicy)
}

// equalFamilyVariants compares two family-variant maps, an absent and an empty
// map being the same.
func equalFamilyVariants(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for family, id := range left {
		if other, ok := right[family]; !ok || other != id {
			return false
		}
	}
	return true
}

// equalRetryPolicy compares two policies by value, an absent one differing from
// every present one.
func equalRetryPolicy(left, right *RetryPolicy) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return equalRetryBudget(left.RequestMaxRetries, right.RequestMaxRetries) &&
		equalRetryBudget(left.StreamMaxRetries, right.StreamMaxRetries)
}

// equalRetryBudget compares two budgets by value, since two independent clones
// hold different pointers to equal numbers.
func equalRetryBudget(left, right *uint64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
