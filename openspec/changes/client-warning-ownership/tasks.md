## 1. Specifications

- [x] 1.1 Write the deltas of `client-verification` and `product-quality`. Done when the Change validates in strict
      mode and the lane's archive rehearsal reports every merged specification within the size limit.

## 2. The declaration of written keys

- [x] 2.1 Give `internal/adapter` one declaration of the configuration keys that an adapter writes, as dotted names,
      and make each adapter compute its own from the tables and structures that write them: Claude Code's
      `managedEnvironmentKeys` and `projectSettings`, Codex's root selections, scheduler targets and provider table,
      and Hermes's `modelKeys`, selected model and owned providers. Done when each client's declaration is a value
      of the adapter and no adapter keeps a second list beside the one it writes from.
- [x] 2.2 Add the test that fails when a projection writes a key its adapter's declaration omits, for each of the
      three clients. Done when removing one key from a declaration turns that client's test red.

## 3. The verdict

- [x] 3.1 Make `clientverification.Diagnostic` take the client's declaration and fail only for a diagnostic that
      names one of its keys; return a notice otherwise, keeping the message free of the client's sentences and the
      lines behind `ClientReport`. Done when a diagnostic naming an unowned key produces a notice whose message names
      no client text, and one naming an owned key produces the failure with that key's remedy.
- [x] 3.2 Generalize the key grammar so that each client's dotted form is recognized and a sentence, a value or a
      provider request field in backticks is not. Done when the table of `verify_test.go` covers Codex's bracketed
      path, Claude Code's settings key, Hermes's YAML path and each rejected look-alike.
- [x] 3.3 Carry the notice through the check: `result` holds each client's notices, the text output shows them under
      `--verbose`, and every depth that ran a session reports them. Done when a client that prints an unowned warning
      passes the client-depth check and shows that warning only with `--verbose`.
- [x] 3.4 Add `clients[].notices` to the JSON document and move `schema_version` to 8. Done when the golden document
      test carries the field and the version, and no other field of the document changes.

## 4. Verification

- [ ] 4.1 Run the repository's local gates on the change. Done when `mise run check` passes on the lane head and the
      coverage floor of `.config/checks/coverage/policy.toml` is met for every changed package.
- [ ] 4.2 Have the change reviewed by a reviewer that has not seen it, and answer every finding in code or in this
      Change's design. Done when each finding names its disposition.
