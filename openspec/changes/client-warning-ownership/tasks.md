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

- [x] 4.1 Run the repository's local gates on the change. Done when `mise run check` passes on the lane head and the
      coverage floor of `.config/checks/coverage/policy.toml` is met for every changed package.
- [x] 4.2 Have the change reviewed by a reviewer that has not seen it, and answer every finding in code or in this
      Change's design. Done when each finding names its disposition. Two reviewers that had not seen the Change ran
      on 2026-12-05 and 2026-12-06; their findings are 5.1–5.5 and 5.6–5.8, each answered in code, tests or D2's
      table, and the second review's fourth finding was this ledger, answered by rerunning the gates on the head
      that carries the first three.

## 5. The review's findings

- [x] 5.1 A wildcard declaration claimed configuration AIGW never wrote: `providers.*` and `model_providers.*` met a
      bare field name or another provider's table through a suffix rule. Done when the suffix rule is gone, each
      declaration names its own entries concretely, and the table of `verify_test.go` holds a request field alone and
      another provider's table as notices.
- [x] 5.2 A session that failed dropped the notices it had already read; Claude's auxiliary probe dropped its own.
      Done when each adapter returns its notices beside its error, the check records them before reading the verdict,
      and the auxiliary probe's notices join the session's.
- [x] 5.3 Hermes's declaration test could not fail: a provider entry's path stood in for every field beneath it. Done
      when the test matches each written path against a declaration that names it, and fails on a removed key.
- [x] 5.4 The declaration was a second hand-written list for Claude and Hermes, as D2 denied. Done when each name the
      projection writes is a constant that the declaration reads.
- [x] 5.5 No document test carried `clients[].notices`, and the field had moved the document's key order. Done when
      the acceptance document decodes the field, a `--json --verbose` run asserts it, and the field stands last.
- [x] 5.6 The second review: Hermes declared only the selected provider while `project` writes every connected one.
      Done when the declaration reads the plan's written provider IDs and a two-provider fixture is covered.
- [x] 5.7 The second review: Codex's evidence analysis and its second turn still dropped a notice they had read. Done
      when every one of those paths returns what it collected, pinned by a failed-evidence test.
- [x] 5.8 The second review: the failing row returned before its notices were rendered, so the text output showed
      none. Done when a failing client's row renders them and Hermes's auxiliary slots classify by the declaration.
