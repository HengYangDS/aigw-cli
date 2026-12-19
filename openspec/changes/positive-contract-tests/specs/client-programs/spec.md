## REMOVED Requirements

### Requirement: Client commands declare a program or an extensions directory

**Reason**: Its scenario "The retired flag is used" named a flag that no longer exists; the requirement itself states the two declared flags.
**Migration**: Added as 'Client commands declare exactly a program or an extensions directory' without that scenario; the `command-line` requirement 'Each command declares only its own flags' owns undeclared-flag refusal.

## ADDED Requirements

### Requirement: Client commands declare exactly a program or an extensions directory

`aigw client enable` and `aigw client edit` SHALL take `--program <path>` or `--extensions <dir>`, never both, and
enable SHALL require neither. A declaration SHALL replace the client's other one. A `--program` inside a versioned
directory of the client's extension SHALL be refused with the `--extensions` command that declares the same program,
and `--extensions` SHALL be refused for Claude Desktop and Hermes, which have no editor extension. A refusal SHALL
change nothing.

#### Scenario: A client is enabled without a program flag

- **WHEN** `aigw client enable codex` runs without `--program` or `--extensions` and discovery finds `codex` on the
  PATH
- **THEN** it SHALL enable Codex, write the found path as Codex's `program`, say so in its output and synchronize
  Codex with it
- **AND** when discovery finds none, it SHALL write none of Codex's files and exit non-zero with the missing-program
  repair.

#### Scenario: Both flags are given

- **WHEN** `aigw client edit codex --program <path> --extensions <dir>` runs
- **THEN** it SHALL refuse before any change, naming both flags.

#### Scenario: A program path names a version of the extension

- **WHEN** `aigw client edit codex --program <dir>/openai.chatgpt-26.10.0-darwin-arm64/bin/macos-aarch64/codex` runs
- **THEN** it SHALL refuse before any change
- **AND** its fix SHALL be `aigw client edit codex --extensions <dir>`.

#### Scenario: A client without an editor extension

- **WHEN** `aigw client enable hermes --extensions <dir>` runs, or the same for Claude Desktop
- **THEN** it SHALL refuse before any change, naming `--program`.

#### Scenario: An edit replaces the other declaration

- **WHEN** `aigw client edit codex --program <path>` runs while Codex declares `extensions`
- **THEN** Codex SHALL declare that `program` and no `extensions`
- **AND** `--extensions <dir>` SHALL likewise replace a declared `program`.

#### Scenario: An extensions directory resolves to no program

- **WHEN** `aigw client edit codex --extensions <dir>` names a directory that resolves to no runnable program of
  Codex's extension
- **THEN** it SHALL refuse before any change, with the same cause that a sync would give, without running a program.
