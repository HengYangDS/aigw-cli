# Tasks

## 1. A withdrawal refuses a client file that still holds AIGW's content without its record

- [x] 1.1 Add `adapter.UnrecordedWithdrawal` in `internal/adapter/conflict.go`, use it from Claude Code's
      `refuseUnrecordedWithdrawal` with the remedy naming every managed environment key, and pin it with a test that
      fails without the new remedy text. Done when `internal/adapter` and `internal/adapter/claude` pass.
- [x] 1.2 Refuse Claude Desktop's withdrawal when the AIGW profile file or its `_meta.json` entry exists without the
      state record, naming the file, the record and the fix. Done when a test that deletes the state file with the
      profile present gets the conflict and the profile and shared settings stay unchanged.
- [x] 1.3 Refuse Codex's restore transition when the config holds `[model_providers.aigw]` or a `# managed by AIGW`
      line and the state file is missing, through one helper that `refuseUnrecordedProvider` shares. Done when a
      test that deletes the state file with the provider table or a managed line present gets the conflict and the
      config stays unchanged.
- [x] 1.4 Refuse Hermes's withdrawal when the YAML holds an `aigw` or `aigw-…` provider entry or a `key_cmd` that
      invokes Hermes's credential command and the record is missing. Done when a test that deletes the record with
      such a provider present gets the conflict and the file stays unchanged, and a file with no AIGW content still
      withdraws as unchanged.

## 2. Claude Code's withdrawal without the first record restores no user value

- [x] 2.1 In `internal/adapter/claude/settings_withdrawal.go`, call `restoreOriginalSettings` only when
      `change.stateBefore.Exists`. Done when a test with the state record deleted and a user `ANTHROPIC_AUTH_TOKEN`,
      `ANTHROPIC_API_KEY` and `ANTHROPIC_MODEL` in `env` keeps those keys after withdrawal, removes only the entries
      the owned-settings record names, and `internal/adapter/claude` passes.

## 3. Uninstall withdraws without a configuration and claims only what it did

- [x] 3.1 Add the unconfigured withdrawal to the synchronization package: build the in-memory before/after pair from
      the admission and each adapter's default or discovered target, plan and apply it through the adapter contract
      without writing the configuration snapshot, and expose it for preview and run. Done when a unit test with no
      configuration and a Claude Code or Codex file holding AIGW's settings plans and applies the withdrawal,
      creates no `aigw.toml`, and a refusal leaves every file unchanged.
- [x] 3.2 In `internal/cli/self/uninstall.go`, run the unconfigured withdrawal when `aigw.toml` is absent, refuse
      before removing the program when it fails, and make the success line, impact lines and JSON report only what
      happened: client files changed or none found. Done when the uninstall tests cover configured, unconfigured
      with AIGW content, unconfigured with nothing to withdraw, and a refused client file, and `cmd/aigw` script
      tests pass with updated goldens.

## 4. Uninstall removes only the running program

- [x] 4.1 In `internal/cli/self/uninstall.go`, refuse a `--path` that is not the running executable before any
      withdrawal through `platform.SameFile`, naming the running executable. Done when a test naming a different
      file removes nothing and changes no client file, and a test naming the running executable through a symbolic
      link succeeds.
- [x] 4.2 Make `program.RollbackPath` return an error for a path with no folder separator and update every caller
      and test. Done when `RollbackPath("aigw")` returns an error, every caller reports it, and the `internal/program`,
      `internal/cli/self`, `internal/cli/acceptance` and `tools/release` packages pass.

## 5. Versioned readers are removed after a withdrawal leaves no client enabled

- [x] 5.1 Add `secret.PruneEntrypoints` to remove only owned reader pairs in the `credential` namespace, leave
      foreign or incomplete entries and report them, remove the namespace folder when empty, and return path, counts
      and bytes. Done when tests cover an owned pair, a foreign entry, a wrong-mode entry, an empty namespace and an
      absent namespace.
- [x] 5.2 Call the prune after a successful commit whose configuration has no enabled client and after the
      unconfigured withdrawal, and report it in `aigw self uninstall`'s text and JSON with the folder path and the
      readers and bytes removed. Done when disabling the last client and uninstalling remove the readers, disabling
      one of two enabled clients keeps them, and the uninstall output names the folder and size.

## 6. Documentation

- [x] 6.1 Record the fixes under `CHANGELOG.md`'s Unreleased Fixed section, update
      `docs/architecture/security-model.md` for the reader removal rule and the uninstall claim, add a decision
      record for the reader removal rule, and update `README.md` where it states the old uninstall or reader
      behaviour.

## 7. Verification

- [x] 7.1 Run `mise exec --locked -- go run ./tools/ci fast` and the touched packages' tests. Done when both exit
      zero.
- [ ] 7.2 Run `mise run check` at the branch head. Done when it exits zero with coverage at or above the floor.

## Workflow follow-up

- Independent review of the whole range, then archive, full proof, land, closeout, propose, PR, publish and retire.
