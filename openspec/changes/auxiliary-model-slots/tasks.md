## 1. Configuration and selection

- [x] 1.1 Add `auxiliary` to the family in `internal/domain` and to the family document in `internal/store`.
      Refuse a family that names itself or an undeclared family, naming the family and the field. Write the field
      in `aigw config export`. Done when tests for the three scenarios of "A family names its auxiliary family"
      pass, and a configuration without the field loads and exports byte for byte as before.
- [x] 1.2 Resolve each selection's auxiliary model in the domain, as the first model of the auxiliary family on the
      selected provider that admits the selected protocol, or none with its reason. Use the listing that
      `FamilyModels` already does, not a second listing. Done when tests for the scenarios of "A client's
      auxiliary model is the listed model of the auxiliary family" pass at the domain level.

## 2. Shared record of newly owned settings

- [x] 2.1 Move Claude Code's record of newly owned settings (`.aigw-owned-keys.json`) from
      `internal/adapter/claude` to `internal/adapter`, unchanged in format, so that any adapter can own a setting
      through it. Done when Claude Code's existing tests pass unchanged, and a record written by the 0.13.1 code is
      read and written back byte for byte.

## 3. Claude Code

- [x] 3.1 Project `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` as an entry of the shared record. A value that the user set
      wins, and withdrawal restores the earlier value. Done when tests for the three scenarios of "Claude Code runs
      its background work on the auxiliary model" pass, and the other `env` keys keep their bytes.
- [x] 3.2 Make the client-depth check run Claude Code once on its `haiku` alias, and confirm that the request names
      the auxiliary model, reading the request's model from Claude Code's own JSON output. Done when the check's
      tests pass on Claude Code's stream as 2.1.332 writes it against a local endpoint, and the check's result names
      the Claude Code version.
- [x] 3.3 Add a `client_acceptance` journey in `tools/release`. It runs the installed Claude Code interactively,
      through a pseudo-terminal, against the journey server, with AIGW's projected settings. It records the
      version and each request's model. Done when the journey passes: the request without tools names the
      auxiliary model, and the turn names the selected model. Passed with Claude Code 2.1.332 on `64b18dfc4`.

## 4. Hermes

- [x] 4.1 Project `provider` and `model` into `auxiliary.approval`, `auxiliary.title_generation` and
      `auxiliary.compression`, with entries in the shared record. Follow the user-owned rules and the window rule
      of "Hermes runs approval, titles and compression on the auxiliary model". Done when tests for its five
      scenarios pass, and the new scenario of "A Hermes configuration keeps what AIGW does not own" passes.
- [x] 4.2 Make Hermes's real-client journey in `tools/release` run the installed Hermes's `hermes doctor` in the
      journey's home, and require its auxiliary routing to resolve each slot that AIGW wrote at its entry's host,
      recording the Hermes version. Done when the Hermes journey of `TestNativeClientJourney` passes with that step.
      Passed with Hermes v0.23.5+2 on `64b18dfc4`.

## 5. Reporting

- [x] 5.1 Add `auxiliary_model` and `auxiliary_detail` per client to `aigw status`, `aigw check` and the selection
      previews, each document one `schema_version` higher, with one text line per client. Done when the
      documents' tests and the text tests pass.

## 6. Rollback

- [x] 6.1 Extend the release lifecycle acceptance in `tools/release`: write the auxiliary settings, restore a
      configuration without `auxiliary`, then roll back to the predecessor and synchronize. Done when the
      acceptance test asserts both scenarios of "The previous release keeps every auxiliary setting as written".
      Passed against released 0.13.0 on `64b18dfc4`.

## 7. Documents and team file

- [x] 7.1 Document `auxiliary` in the team-file guide. Declare an auxiliary family in `manifests/team.toml` for each
      family of a line that has a smaller qualified family: Claude to Haiku, GPT to Luna, Gemini to Hydrogen. The
      smallest family of each line declares none. Done when the team file loads, its export is byte-identical, and
      the guide passes the prose gate.
- [x] 7.2 Add the `Unreleased` entries of `CHANGELOG.md`: the field, the two clients' slots, the JSON fields, and the
      breaking note for a configuration that declares `auxiliary`. Done when the prose gate passes.

## 8. Local gates and review

- [x] 8.1 Run the commit gates, and `mise run check` through the host queue, on the final implementation head. Done
      when both pass. Passed on `9a6da5ad0`, statement coverage 95.77%.
- [x] 8.2 Have the whole change reviewed once by a reviewer that has not seen it. Done when each finding is answered
      in code or in `design.md`. Reviewed at `494462f8b`; answered in D7.
