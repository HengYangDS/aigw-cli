package diagnostic

import "net/http"

// Credential carries the Provider-owned values that an Account diagnostic
// reads, independently of the Account's inference API Token. UserID is empty
// for a probe that reads none.
type Credential struct {
	SystemToken string
	UserID      string
}

// Reads names what a balance probe reads beside its balance token. Every rule
// about the balance credentials outside the probe, from the flags that store
// them to the fixes that name them, derives from it.
type Reads struct {
	// UserID is the balance user ID, which the provider's account API takes
	// with the balance token.
	UserID bool
	// Token is the provider's API Token, which the probe finds among the
	// account's Tokens to report its quota.
	Token bool
}

// Sender sends one request and returns its response without following a
// redirect, so that a Credential never reaches another origin.
type Sender interface {
	Send(request *http.Request) (*http.Response, error)
}
