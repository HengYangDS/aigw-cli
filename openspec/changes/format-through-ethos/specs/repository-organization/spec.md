## MODIFIED Requirements

### Requirement: Native Markdown formatting preserves semantic containers

Current authored Markdown SHALL use the locked original Prettier formatter with
preserved prose wrapping and native embedded-language formatting, as ETHOS's format
ownership selects it. The fix and check commands, locally and in hosted CI, SHALL run
that ownership through ETHOS without ambient configuration. Other lint rules SHALL
accept formatter-canonical containers; immutable archives and native byte-exact
ignores SHALL remain unchanged.

#### Scenario: Canonical lists retain their semantic separation

- **WHEN** native Prettier formats tight, loose, nested or quoted lists, including
  wrapped paragraphs, fenced examples and tables
- **THEN** the existing check SHALL accept the native output without a spacing
  postprocessor or custom paragraph parser
- **AND** native ignored examples and unrelated source SHALL retain their bytes.

#### Scenario: A real formatting journey converges once

- **WHEN** authored inputs differ from their native canonical output
- **THEN** the check SHALL refuse without mutation
- **AND** the fix SHALL produce the native output on that same inventory
- **AND** a second fix SHALL leave every byte unchanged and the check SHALL pass.

#### Scenario: An official OpenSpec artifact keeps its owner's bytes

- **WHEN** an active Change's Markdown uses asterisk emphasis that Prettier would
  rewrite
- **THEN** the check SHALL accept it and the fix SHALL leave its bytes unchanged
- **AND** the same text in authored Markdown outside OpenSpec SHALL be refused as
  drift.
