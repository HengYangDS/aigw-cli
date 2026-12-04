package invocation

import (
	"aigw-cli/internal/balanceprobe"
	"aigw-cli/internal/secret"
)

// BalanceUserID says whether the balance credentials of a provider whose
// balance probe is of kind take a user ID, from what that probe reads: required
// and allowed where it reads one, neither where it reads none, and allowed but
// not required where this build lacks the probe and so cannot tell.
func BalanceUserID(kind string) (required, allowed bool) {
	reads, known := balanceprobe.Reads(kind)
	if !known {
		return false, true
	}
	return reads.UserID, reads.UserID
}

// BalanceStore is the command that stores a provider's balance credentials,
// with --balance-user-id where its balance probe of kind requires one.
func BalanceStore(id, kind string) string {
	command := "aigw provider edit " + id + " --balance-token-stdin"
	if required, _ := BalanceUserID(kind); required {
		command += " --balance-user-id <user-id>"
	}
	return command
}

// BalanceVariables names the variables from which the read-only environment
// backend reads a provider's balance credentials: the balance token's, and the
// balance user ID's where its balance probe of kind allows one. Every other
// backend has none.
func BalanceVariables(store secret.Store, id, kind string) []string {
	if !secret.IsReadOnly(store) {
		return nil
	}
	variables := []string{secret.BalanceTokenEnvironmentKey(id)}
	if _, allowed := BalanceUserID(kind); allowed {
		variables = append(variables, secret.BalanceUserIDEnvironmentKey(id))
	}
	return variables
}
