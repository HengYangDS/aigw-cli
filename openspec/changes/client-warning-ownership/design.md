## Context

`aigw check <client> --depth client` runs one real session of the client (`internal/cli/check/ladder.go` `session`)
and takes its `Diagnostic` for an incomplete verification. The diagnostic is produced by `process.DiagnosticFailure`,
a byte classifier over the client's standard error that sees a line as a diagnostic when a warning symbol begins it
or a line carries `warn`, `error`, `fatal`, `traceback` or a `*warning` field. `clientverification.Diagnostic`
(`internal/adapter/verification/verify.go`) turns that into an AIGW sentence and a remedy, and recognizes exactly one
kind of configuration key: the TOML path Codex writes into its deprecation message.

That classifier is shared. `internal/adapter/support.go` uses it to suppress the diagnostics of an external
credential helper, `internal/adapter/claude` and `internal/adapter/codex` use it for their version and catalog
probes, and `tools/ci`, `tools/release` use it to reject a green run that printed a warning. Only the client-depth
verdict is at stake here.

Two facts from the owner's host bound the design. Codex 0.169.0 named `[features].multi_agent` as an `error` item
before the turn started; AIGW writes no such key, the owner had set it on Codex's own advice, and the removal that
made the check pass was the owner's configuration change, not AIGW's. Hermes printed `⚠ install out of sync (npm: not
installed or outdated)` on every start while its store was fine for the session that followed; the warning described
the operator's Hermes installation, which AIGW does not own.

## Goals / Non-Goals

- **Goal:** the client-depth verdict answers the question it asks — did the selected route carry a real session of
  the client — and fails on a client diagnostic only when that diagnostic concerns what AIGW wrote.
- **Goal:** a diagnostic that does not fail the check is still reported, bounded and redacted, and no field of it is
  lost silently.
- **Goal:** the set of keys that each adapter writes has one owner, derived from the structures that write them.
- **Non-goal:** changing what `aigw sync`, `client list` or `client edit` do with a warning.
- **Non-goal:** relaxing the version and catalog probes, or the repository gates in `tools/ci` and `tools/release`.
- **Non-goal:** deciding whether a client's installation state is correct. AIGW does not own that state, and this
  Change does not start to.

## Decisions

### D1. Whose key it is decides the verdict

A client diagnostic fails the client-depth check when it names a configuration key that AIGW writes for that client,
and only then. Otherwise it is a notice: reported, and the check continues to the answer.

Alternatives rejected:

1. _Keep every warning fatal, and repair the causes._ This is today's behavior. It cannot repair causes AIGW does not
   own — Hermes's install state, a key the owner set on the client's advice — so it reports the route as unproved
   forever, or until someone edits configuration AIGW never wrote.
2. _Accept every warning that follows a successful answer._ The position of a line in the stream does not tell whose
   configuration it concerns: Codex's deprecation arrives before `turn.started` and still describes a key that would
   break the next session. Position is a weaker signal than identity.
3. _Name a known list of client warnings that are acceptable._ The list goes stale with every client release, and the
   first warning it does not list fails the check for the same wrong reason as today.
4. _Ask the client to validate its own configuration first._ Codex's `--strict-config` already refuses a bad file at
   start, so a warning that survives it is not a parse error; for Hermes and Claude Code there is no equivalent
   command, and one would add a program run to every check.

### D2. The keys are declared once, by the code that writes them

Each adapter declares the dotted keys it writes, and the declaration is computed from the same tables and structures
that the projection writes — not from a second list maintained beside them:

| Client      | Declaration                                                                                                                                                                                                                               | Source of truth                                                                                                   |
| ----------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| Claude Code | `model`, `apiKeyHelper`, `modelOverrides`, every key of `ownedSettings` (`env.ANTHROPIC_DEFAULT_HAIKU_MODEL`), and both `env.<NAME>` and `<NAME>` for each of `managedEnvironmentKeys`                                                    | `managedEnvironmentKeys`, the constants `projectSettings` writes, `ownedSettings`                                 |
| Codex       | `model`, `model_provider`, `model_catalog_json`, `agents.*` and `features.multi_agent_v2.*` scheduler keys with the retired `agents.max_concurrent_threads_per_session`, and `model_providers.aigw.<field>` for AIGW's own provider table | `projectCodex`, `codexSchedulerKeys`, `codexRetiredSchedulerKeys`, `codexProviderProjection`, `modelProviderAIGW` |
| Hermes      | `model.<field>` for each of `modelKeys`, and every `providers.aigw-<provider>-<protocol>` entry that `project` writes — each connected provider's, not only the selected one's, read from the plan                                        | `modelKeys`, `Plan.ProvidedIDs`                                                                                   |

A key belongs to the declaration when the adapter writes it under AIGW's ownership; the projection guard that already
refuses an outside edit of a written value is the same ownership. A projection that writes a key the declaration
omits fails the adapter's own test, so the declaration cannot drift behind a new write.

The declaration is compared against a diagnostic in the client's own dotted form: `[features].multi_agent` from Codex,
`model`, `apiKeyHelper` or `env.X` for Claude Code's JSON settings, `model.provider` or `providers.X` for Hermes's
YAML. A name is a span in backticks, with a bracketed table written as its dotted path, matched on whole segments. A
declared key that names a value AIGW writes whole — Hermes's `providers.aigw-<provider>-<protocol>` entry, which
`project` rebuilds — also names the paths beneath it; nothing else does.

Every entry names one concrete key, and no entry is a wildcard. Codex declares `model_providers.aigw.<field>` and
Hermes `providers.aigw-<provider>-<protocol>`, never `model_providers.*` or `providers.*`: another provider table is
configuration AIGW neither writes nor repairs, and a check that claimed it would fail on a fault the operator must fix
and AIGW cannot. The matcher has no rule that reads a shorter name as a declared longer key: `base_url` alone, or
`[model_providers.native].base_url`, is a notice. A client that prints one key in two forms has both declared —
Claude Code's `env.ANTHROPIC_BASE_URL` setting and its `ANTHROPIC_BASE_URL` variable are two entries — so that no
form rests on a guess. A key the client quotes in another form (a `wire_api` request field, a sentence, a value) is
not a configuration key, and stays a notice.

### D3. A notice is bounded, redacted, and shown on request

The notice keeps the `reportedError` discipline: AIGW's sentence, none of the client's sentences in the message, the
client's own lines only through `ClientReport(credential)` under `--verbose`, at most four lines of at most 300
runes, each redacted against the session's credential and with the home directory written as `~`. The JSON document
carries the same lines in `clients[].notices`, and `schema_version` moves to 8 as the command-output contract
requires for an added field.

A notice is reported at every depth that ran the session, not only at the client depth: `aigw check` at its default
depth names the deeper check that a session would run, and a notice from a session that did run must be visible. It is
also kept when the session then fails: a failed session's reader needs to know which of the client's lines are not
AIGW's to repair, so the adapters return their notices beside the error and the check records them before it reads the
verdict.

A check keeps at most four notices per client, the same bound as a report's lines, and drops a repeat of one it
already holds only when the client's text is identical. Two different warnings are never merged: a notice silently
merged away is a fault no reader sees, and a client printing more than four distinct warnings is one whose own
`--verbose` run shows them whole.

The rule holds at every probe of a client, not only at its session: Hermes's auxiliary slots and Claude Code's haiku
alias classify their own diagnostics by the same declaration, so a warning about configuration AIGW does not write
leaves that probe's answer deciding there too.

A session whose Token an external credential helper supplies gives the check no credential, and `ClientReport` then
yields no line by design: AIGW cannot take out a credential it does not hold. The row says so in place of the
`--verbose` pointer, which would send the reader to an empty report, and names the client itself as the way to read
what it printed.

### D4. The classifier keeps its meaning for every other caller

`process.DiagnosticFailure` stays as it is: a warning is still a warning for the credential-helper suppression, the
version and catalog probes, and the repository gates. Only `clientverification.Diagnostic`'s verdict changes. A
second classifier would be a second authority for the same bytes; the Change instead gives `Diagnostic` the client's
declaration and decides ownership there, where the check's question is already framed.

## Risks / Trade-offs

- **A real configuration fault becomes a notice.** If AIGW writes a key wrongly and the client complains about it in
  a form the declaration does not recognize — say a value rather than a dotted key — the check passes with a notice.
  _Mitigation:_ the declaration carries every key the adapter writes, and the symptom of a wrong value is usually a
  failed session, not a warning. The notice is shown at the first `--verbose`.
- **A client renames a key.** A client's deprecation of `[features].multi_agent` names a key AIGW does not write, and
  the check passes; that is the intended outcome, and the owner's own configuration is the client's to keep.
- **The declaration drifts.** The declaration is computed from the writing structures and pinned by a test that
  fails when a projection writes a key outside it. The cost is one test per adapter, not a maintained list.
- **The JSON field is breaking.** `schema_version` 8 is a version bump for a reader, as the contract requires; the
  release notes name the added field.

## Migration Plan

No stored state changes: no projection, no record, no schema of the configuration file, no credential. An existing
installation reads the new declaration on its next `aigw check`. A reader of the JSON document learns the added field
from the release notes. Rollback is the previous binary: the verdict, the field and the version go back together.

## Open Questions

None. The owner decided the rule on 2026-12-05; the declaration's exact contents come from the code that writes them,
and the tests pin them.
