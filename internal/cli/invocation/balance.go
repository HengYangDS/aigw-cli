package invocation

import (
	"slices"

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

// BalanceExists observes, without reading a value, whether a provider holds
// the balance credentials that its balance probe of kind reads: with the
// read-only environment backend, every variable that the probe requires, the
// balance user ID's only where it requires one; with any other backend, the
// stored slot, whose contents only the probe's own read checks. show, status
// and balance's fix all judge availability through it.
func BalanceExists(store secret.Store, providers secret.DiagnosticCredentialStore, id, kind string) (bool, error) {
	present, err := providers.Exists(id)
	if err != nil || !present || !secret.IsReadOnly(store) {
		return present, err
	}
	if required, _ := BalanceUserID(kind); required {
		return slices.Contains(secret.EnvironmentVariables(store, id), secret.BalanceUserIDEnvironmentKey(id)), nil
	}
	return true, nil
}
