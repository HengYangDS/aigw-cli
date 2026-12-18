# Tasks

## 1. Ownership records require a complete origin

- [x] 1.1 `claude.decodeSettingsState` requires the `original` object with `file_existed`, `api_key_helper`, `model`
  and `environment`, every managed environment key present, each optional value shaped as an object with `present`
  and, when present, a value, and no trailing JSON value. Done: tests refuse each missing field and trailing data,
  and accept a complete record.
- [x] 1.2 `claudedesktop.decodeOwnedState` requires the `original` object with all six fields and each optional value
  shaped. Done: tests refuse a record without `original` or a field and withdraw nothing.
- [x] 1.3 A withdrawal with an incomplete Claude Code settings state or Claude Desktop ownership record reports it
  unreadable and leaves the settings, profile and configuration files unchanged. Done: tests compare the files
  before and after.

## 2. Verification compares the reported model

- [x] 2.1 `claude.verifyRuntime` rejects a primary-route result whose reported model is nonempty and differs from the
  selected upstream model; the auxiliary alias compares with the auxiliary model in its declaration and result.
  Done: tests fail a mismatched `system/init` model and pass an absent one.
- [x] 2.2 `verification.Diagnostic` classifies each diagnostic record: an owned key on any record fails, the
  model-metadata warning fails only on a record that names the selected model and carries both phrases, and a
  descendant key reports the declared key. Done: tests cover a notice naming the selected model beside another
  model's warning, an owned warning after another warning, and a descendant key.
- [x] 2.3 `verification.clientLines` keeps at most the report bound across all groups, deduplicates across groups and
  processes a line after classification. Done: tests feed more lines than the bound and duplicate earlier and later
  lines.

## 3. Claude Desktop profile ownership

- [x] 3.1 Claude Desktop records whether `entries` existed and withdraws an originally empty array as `[]` rather
  than deleting it. Done: a test withdraws from `entries: []` and reads `entries: []`.
- [x] 3.2 A converged projection leaves an unchanged AIGW entry in place when another profile follows it. Done: a
  test compares the entry order before and after.
- [x] 3.3 `selectionChanges` compares the single entry with AIGW's ID against the expected name, and a model entry
  with a property outside `name`, `labelOverride` and `behavesAs` or a non-string value is reported as changed.
  Done: tests cover a renamed entry beside a duplicate and an unknown model property.

## 4. Claude Code inspection and verification fixes

- [x] 4.1 `InspectSettings` reports a present non-string `model` as unreadable settings. Done: a test reads the error
  for `"model": 7`.
- [x] 4.2 `synchronizationRefusal` takes the selected runtime and validates the owned-settings record and restore
  drift through `planOwnedSettings`. Done: a test makes the owned-settings record unreadable and status reports it
  unreadable; a restored setting with a different original reports not synchronized.
- [x] 4.3 `unsynchronizedOwnedSetting` reports drift when a restored setting differs from the original its record
  names. Done: a test edits a recorded-original setting and reads drift.
- [x] 4.4 `Verify` isolates the projection with an empty previous model when no model is selected. Done: a test
  verifies with a zero model adapter and no panic.

## 5. Contract, discovery and report bound

- [x] 5.1 The adapter contract checks that inspection and each verification leave the fixture unchanged, and that
  planning a converged projection changes nothing. Done: the contract test passes for every fixture.
- [x] 5.2 Discovery checks execute access for the effective credentials on Unix. Done: a test removes the execute
  bit and sees the executable refused.
- [x] 5.3 `clientLines` keeps at most four distinct lines across first, marked and plain groups. Done: a test
  prints five lines and reads four.
