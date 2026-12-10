## MODIFIED Requirements

### Requirement: repository text quality has one mature owner per concern

Portable byte invariants SHALL be declared in `.editorconfig` and verified by a
locked cross-platform EditorConfig implementation. Current product Markdown
SHALL be formatted by Prettier under ETHOS's format ownership, linted by markdownlint,
and checked for explicit link validity by lychee. Repository-specific analyzers SHALL
NOT duplicate those responsibilities or infer undeclared links. OpenSpec artifacts
SHALL remain outside formatter rewriting.

#### Scenario: a current text artifact violates its declared contract

- **WHEN** a tracked text file violates `.editorconfig` or a current Markdown
  file violates the locked formatter, linter, or explicit-link contract
- **THEN** repository verification SHALL reject the exact artifact
- **AND** the responsible mature tool SHALL emit the diagnostic.
