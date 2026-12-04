package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"aigw-cli/internal/balanceprobe"
	"aigw-cli/internal/balanceprobe/diagnostic"
	"aigw-cli/internal/cli/invocation"
	"aigw-cli/internal/domain"
	"aigw-cli/internal/secret"
	"aigw-cli/internal/secret/probe"
	"aigw-cli/internal/terminal"

	"github.com/spf13/cobra"
)

// The states of one provider's balance report.
const (
	balanceReported = "reported"
	balanceNoProbe  = "no_probe"
	balanceFailed   = "failed"
)

// balanceTimeout bounds one provider's balance probe.
const balanceTimeout = 15 * time.Second

// errNoBalanceUserID reports balance credentials without the user ID that the
// provider's balance probe reads.
var errNoBalanceUserID = errors.New("the balance credentials hold no balance user ID")

func newBalanceCommand(runtime invocation.Context) *cobra.Command {
	var jsonMode bool
	cmd := &cobra.Command{
		Use:   "balance [provider...]",
		Short: "Report the balance and Token quota of every provider, or of those named",
		Long: "Report the balance and Token quota of every provider, or of those named, through each provider's balance probe.\n" +
			"A provider without a balance probe says so and does not fail; a probe that fails hides no other provider. " +
			"A provider that reports no Token quota, such as AIHubMix, reports its balance alone.",
		Example:           "aigw provider balance\naigw provider balance dmxapi\naigw provider balance dmxapi ucloud --json",
		ValidArgsFunction: invocation.CompleteProviders(runtime),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBalance(cmd, runtime, args, jsonMode)
		},
	}
	cmd.Flags().BoolVar(&jsonMode, "json", false, "Write the balances as JSON")
	return cmd
}

func runBalance(cmd *cobra.Command, runtime invocation.Context, args []string, jsonMode bool) error {
	cfg, err := runtime.LoadConfiguration()
	if err != nil {
		return err
	}
	ids, err := balanceProviders(cfg, args)
	if err != nil {
		return err
	}
	document := balanceDocument{Providers: make([]balanceItem, 0, len(ids))}
	next, failures := "aigw check", 0
	for _, id := range ids {
		item, fix := probeBalance(cmd.Context(), runtime, cfg, id)
		item.NextAction, item.NextDetail = terminal.NextSteps(fix)
		if item.State == balanceFailed {
			if failures == 0 {
				next = fix
			}
			failures++
		}
		document.Providers = append(document.Providers, item)
	}
	var failure error
	if failures > 0 {
		failure = fmt.Errorf("the balance probe of %s failed", count(failures, "provider"))
	}
	if jsonMode {
		document.NextAction, document.NextDetail = terminal.NextSteps(next)
		if err := terminal.WriteDocument(runtime.Out, balanceSchemaVersion, failure == nil, document); err != nil {
			return err
		}
	} else if err := renderBalance(runtime, document, next); err != nil {
		return err
	}
	if failure != nil {
		return terminal.Presented(failure)
	}
	return nil
}

// balanceProviders are the providers that balance reports: those named, each
// once in the order given, or else every provider in configuration order.
func balanceProviders(cfg domain.Config, args []string) ([]string, error) {
	if len(args) == 0 {
		if len(cfg.Providers) == 0 {
			return nil, terminal.ProblemError("no provider is configured", "", "", "aigw setup", nil)
		}
		return cfg.ProviderIDs(), nil
	}
	ids := make([]string, 0, len(args))
	for _, arg := range args {
		provider, err := invocation.ResolveProvider(cfg, arg)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(ids, provider.ID) {
			ids = append(ids, provider.ID)
		}
	}
	return ids, nil
}

// probeBalance reports one provider's balance through its balance probe, with
// the fix of a probe that cannot run or fails. A provider without a probe, or
// whose probe this build lacks, is reported as such and has no fix.
func probeBalance(ctx context.Context, runtime invocation.Context, cfg domain.Config, id string) (balanceItem, string) {
	provider := cfg.Providers[id]
	provider.ID = id
	item := balanceItem{ID: id, Label: provider.Label, State: balanceNoProbe}
	switch {
	case provider.BalanceProbe == nil:
		item.Detail = "No balance probe"
		return item, ""
	case !balanceprobe.Supports(provider.BalanceProbe.Kind):
		item.Detail = "This AIGW build has no " + provider.BalanceProbe.Kind + " balance probe"
		return item, ""
	}
	kind := provider.BalanceProbe.Kind
	reads, _ := balanceprobe.Reads(kind)
	item.State = balanceFailed
	credential, err := runtime.Providers.Get(id)
	if err == nil && reads.UserID && credential.UserID == "" {
		err = errNoBalanceUserID
	}
	if err != nil {
		problem, fix := balanceCredentialProblem(runtime.Secrets, id, kind, err)
		item.Problem = problem
		return item, fix
	}
	// A probe that does not look for the provider's Token among the
	// account's Tokens does not read it.
	var token string
	if reads.Token {
		if token, err = runtime.Secrets.Get(id); err != nil {
			problem, fix := tokenProblem(runtime.Secrets, id, err)
			item.Problem = problem
			return item, fix
		}
	}
	ctx, cancel := context.WithTimeout(ctx, balanceTimeout)
	defer cancel()
	report, err := balanceprobe.Probe(ctx, probe.Sender{Client: runtime.HTTP}, provider, token, diagnostic.Credential(credential))
	if err != nil {
		item.Problem = err.Error()
		return item, probeFix(runtime.Secrets, id, kind, err)
	}
	item.State, item.Balance = balanceReported, &report.AccountBalance
	if quota := report.Token; quota != nil {
		item.Token = &balanceToken{
			Name: quota.Name, State: quota.Status, Used: quota.Used, Remaining: quota.Remaining,
			UnlimitedQuota: quota.UnlimitedQuota, RemainingRequests: quota.RemainingCount, UnlimitedRequests: quota.UnlimitedCount,
		}
	}
	return item, ""
}

// balanceCredentialProblem says why the balance credentials of a provider
// whose balance probe is of kind cannot be read or lack what the probe reads,
// and what fixes it. None stored, or no user ID for a probe that reads one:
// store them, or with the read-only environment backend set the variables that
// the probe reads and that are not set, which it checks one by one, since the
// user ID alone supplies nothing and the token alone not enough for such a
// probe. A Keychain item that macOS refuses AIGW names its own fix. Any other
// failure is the backend's, which the provider's credential report shows.
func balanceCredentialProblem(store secret.Store, id, kind string, err error) (string, string) {
	if variables := invocation.BalanceVariables(store, id, kind); len(variables) > 0 {
		set := secret.EnvironmentVariables(store, id)
		missing := slices.DeleteFunc(slices.Clone(variables), func(key string) bool { return slices.Contains(set, key) })
		if len(missing) == 1 && len(variables) == 2 {
			return "the balance credentials are incomplete: " + missing[0] + " is not set, and the other balance variable alone supplies nothing",
				"Set " + missing[0] + " in aigw's environment."
		}
		if len(missing) == 0 {
			missing = variables
		}
		verb := " is not set"
		if len(missing) == 2 {
			verb = " are not set"
		}
		names := strings.Join(missing, " and ")
		return "no balance credentials: " + names + verb, "Set " + names + " in aigw's environment."
	}
	if errors.Is(err, errNoBalanceUserID) {
		return "the balance credentials are incomplete: they hold no balance user ID, which the " + kind + " balance probe reads",
			invocation.BalanceStore(id, kind)
	}
	if errors.Is(err, secret.ErrNotFound) {
		return "no balance credentials are stored", invocation.BalanceStore(id, kind)
	}
	if refusal, refused := errors.AsType[*secret.KeychainItemRefusedError](secret.AfterDeletionStore(err, invocation.BalanceStore(id, kind))); refused {
		return refusal.Title(), refusal.Fix()
	}
	return "the credential backend could not read the balance credentials", "aigw provider show " + id
}

// tokenProblem says why the provider's Token cannot be read, and what fixes
// it: store a missing Token, or set the variable that supplies it; a Keychain
// item that macOS refuses AIGW names its own fix; a backend that failed is
// shown by the provider's credential report.
func tokenProblem(store secret.Store, id string, err error) (string, string) {
	if refusal, refused := errors.AsType[*secret.KeychainItemRefusedError](err); refused {
		return refusal.Title(), refusal.Fix()
	}
	switch {
	// An empty Token is a missing one, as check reports it: no provider
	// accepts it, and storing a Token again replaces it.
	case !errors.Is(err, secret.ErrNotFound) && !errors.Is(err, secret.ErrEmpty):
		return "the credential backend could not read the Token", "aigw provider show " + id
	case secret.IsReadOnly(store):
		return "no Token: " + secret.EnvironmentKey(id) + " is not set", "Set " + secret.EnvironmentKey(id) + " in aigw's environment."
	default:
		return "no Token is stored", "aigw provider rotate " + id
	}
}

// probeFix is the fix of a balance probe that failed. A request without a
// response and a status that a later request may not repeat need the same
// probe again. A refusal of the balance credentials, as HTTP 401 or 403 or a
// refused query, needs new ones; an account that lists no matching Token
// needs the provider's Token replaced; an account with more Tokens than the
// probe's pages hold needs fewer, which no setting changes. Any other
// failure, such as another status or a response that is not the platform's,
// points at the probe's settings in the configuration file. With the
// read-only environment backend the fix sets the variables that the probe of
// kind reads and then runs the probe.
func probeFix(store secret.Store, id, kind string, err error) string {
	status, answered := errors.AsType[*diagnostic.StatusError](err)
	_, unreachable := errors.AsType[*diagnostic.UnreachableError](err)
	_, refused := errors.AsType[*diagnostic.RefusedError](err)
	rerun := "aigw provider balance " + id
	readOnly := secret.IsReadOnly(store)
	switch {
	case unreachable, answered && invocation.TransientStatus(status.Status):
		return rerun
	case refused, answered && (status.Status == http.StatusUnauthorized || status.Status == http.StatusForbidden):
		if readOnly {
			return "Set " + strings.Join(invocation.BalanceVariables(store, id, kind), " and ") + " to balance credentials that the provider accepts, then run `" + rerun + "`."
		}
		return invocation.BalanceStore(id, kind)
	case errors.Is(err, diagnostic.ErrTokenNotListed) && readOnly:
		return "Set " + secret.EnvironmentKey(id) + " to the Token that the provider lists, then run `" + rerun + "`."
	case errors.Is(err, diagnostic.ErrTokenNotListed):
		return "aigw provider rotate " + id
	case errors.Is(err, diagnostic.ErrSearchIncomplete):
		return "The provider lists more Tokens than the balance probe reads; delete the Tokens that you no longer use at the provider, then run `" + rerun + "`."
	default:
		return "Correct the balance probe of provider " + id + " in the configuration file; `aigw config path` prints its location."
	}
}

func renderBalance(runtime invocation.Context, document balanceDocument, next string) error {
	r := invocation.Renderer(runtime)
	r.ProductTitle("Balances")
	for _, item := range document.Providers {
		r.Section(item.Label)
		switch item.State {
		case balanceReported:
			r.Rows(balanceRows(item)...)
		case balanceNoProbe:
			r.Rows(terminal.Field{State: terminal.Info, Label: "Balance", Value: item.Detail})
		default:
			r.Rows(terminal.Field{State: terminal.Fail, Label: "Balance", Value: item.Problem, Details: []string{"Fix: " + item.NextAction + item.NextDetail}})
		}
	}
	r.Next(next)
	return r.Err()
}

// balanceRows are a reported balance and the quota of the provider's Token,
// or a note that the provider reports none.
func balanceRows(item balanceItem) []terminal.Field {
	balance := terminal.Field{Label: "Balance", Value: fmt.Sprintf("$%.4f", *item.Balance)}
	token := item.Token
	if token == nil {
		return []terminal.Field{balance, {State: terminal.Info, Label: "Token quota", Value: "Not reported by this provider"}}
	}
	state, status := terminal.OK, "Enabled"
	if token.State != "enabled" {
		state, status = terminal.Fail, "Disabled"
	}
	remaining := fmt.Sprintf("$%.4f", token.Remaining)
	if token.UnlimitedQuota {
		remaining = "Unlimited"
	}
	requests := fmt.Sprintf("%d requests", token.RemainingRequests)
	if token.UnlimitedRequests {
		requests = "Unlimited requests"
	}
	return []terminal.Field{
		balance,
		{Label: "Token", Value: token.Name},
		{State: state, Label: "Token status", Value: status},
		{Label: "Quota used", Value: fmt.Sprintf("$%.4f", token.Used)},
		{Label: "Remaining quota", Value: remaining},
		{Label: "Remaining requests", Value: requests},
	}
}
