## ADDED Requirements

### Requirement: Tests state the accepted contract positively

Repository tests and specifications SHALL state the accepted contract
positively: the exact closed set, the positive equality or the allowlist that
the code accepts. A test SHALL NOT pin a retired name, file, configuration or
behavior as absent item by item; when something is retired, the contract SHALL
name the set that remains. A refusal or security boundary SHALL be its own
contract over the inputs it must refuse.

#### Scenario: A closed set is tested

- **WHEN** a command tree, a command's flags, a set of environment variables or
  a shipped manifest is tested
- **THEN** the test SHALL assert the complete accepted set by equality or
  allowlist
- **AND** it SHALL exercise refusal with an input outside that set.

#### Scenario: The accepted set changes

- **WHEN** a command, flag, variable or manifest entry is added to or removed
  from a declared set
- **THEN** the positive contract test SHALL fail until the declared set is
  updated.

#### Scenario: A refusal boundary is tested

- **WHEN** code refuses a class of input, such as an unreadable legacy record,
  an unknown schema field, an undeclared flag or an undeclared release source
  variable
- **THEN** a test SHALL cover representative inputs of that class and name why
  the boundary exists.
