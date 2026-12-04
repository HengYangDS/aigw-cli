// Package diagnostic is the seam of the optional provider-native account
// diagnostics: their results, the credential values they read and the sender
// they use. Canonical Accounts belong to domain, and stored credentials to secret.
package diagnostic

// Report is a provider-native, optional account diagnostic result. Core AIGW
// configuration and routing do not require this capability.
type Report struct {
	AccountBalance float64
	// Token is the quota of the provider's Token that AIGW holds, or nil when
	// the provider reports none.
	Token *TokenReport
}

// TokenReport is the quota of the provider's Token that AIGW holds, as the
// provider's account lists it.
type TokenReport struct {
	Name           string
	Status         string
	Used           float64
	Remaining      float64
	UnlimitedQuota bool
	RemainingCount int64
	UnlimitedCount bool
}
