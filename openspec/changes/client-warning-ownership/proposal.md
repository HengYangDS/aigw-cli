## Why

A client's own warning or error fails `aigw check <client> --depth client` today, whoever caused it. On 2026-11-14
Codex 0.169.0 reported `[features].multi_agent` as deprecated in an `error` item, and the client check failed; AIGW
writes no such key, and the owner's configuration had followed Codex's own advice. On 2026-11-16 Hermes printed
`⚠ install out of sync` on every start and the check stopped at Hermes, although the same binary then answered; the
warning described the operator's Hermes store, not anything AIGW projected.

The check's question is whether the selected route carries a real session of the client — the Token, the endpoint,
the model. A warning about a key AIGW never wrote does not bear on that answer, and reporting it as AIGW's failed
verification tells the reader something untrue about the route. A warning about a key AIGW wrote does bear on it: the
projection is then wrong, and AIGW owns the repair. The owner chose this rule on 2026-12-05 20:4x: a client's warning
or error fails the client-depth check only when it names configuration AIGW itself writes; every other warning or
error is reported, and the check passes when the answer passes.

## What Changes

- **Breaking:** a client's native warning or error no longer fails the client-depth check by itself. It fails only
  when it names a configuration key that AIGW writes for that client. Every other diagnostic is reported as a notice:
  shown with `--verbose`, in the JSON document at every depth, and never silently dropped. The verdict then rests on
  the answer, as it already does when no warning appears.
- Each adapter declares the configuration keys it writes, as dotted names, computed from the same structures that
  write them rather than from a list kept beside them: Claude Code's settings keys and its managed environment keys,
  Codex's root selections, its managed provider table and its scheduler keys, and Hermes's selected model, its model
  fields and its provider entries. A projection that writes a key the declaration omits becomes a test failure.
- The classifier distinguishes an owned key from any other quoted text: a diagnostic that names an owned key fails
  with the key and its remedy; a diagnostic that names none is a notice whose text is bounded, redacted and shown
  only on request, as the report of a failed session already is.
- `aigw check`'s JSON document gains each client's notices and moves to `schema_version` 6, the release notes naming
  the new field as the command-output contract requires.

The identity probes (`--version`, the catalog probe) and the repository gates keep their present strictness: this
Change decides the client-depth verdict, and `process.DiagnosticFailure` keeps its meaning for every other caller.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-verification`: the diagnostic rule now states whose warning fails, and a notice is the outcome for every
  other diagnostic.
- `product-quality`: the native-inference scenario distinguishes a key AIGW writes from any other diagnostic.

## Impact

- **Breaking** for a reader who relied on any client warning failing the check: Hermes's out-of-sync installation and
  a client's deprecation of a key AIGW does not write now leave the check passing, with a notice.
- `aigw check --json` gains `clients[].notices` and `schema_version` 6.
- No client file, projection, schema of the configuration file or route changes; no stored credential is read for a
  notice.
- Out of scope: the `aigw sync`, `client list` and `client edit` verdicts; the version and catalog probes' strictness;
  `tools/ci` and `tools/release`, whose warnings remain owned failures; whether a client's install state is correct,
  which AIGW does not own.
