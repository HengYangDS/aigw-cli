## MODIFIED Requirements

### Requirement: A proof runs each test once and in parallel where it can

Each test SHALL run once in a full proof: a gate that selects tests by name SHALL match only the tests of its own build tag, and every gate of the quality graph SHALL run in exactly one gate of the proof. The exhaustive selection tests SHALL run in a test gate of their own, at the same time as the native Go test attempt. A test of the acceptance package SHALL run in parallel unless it changes process state, and the repository's lint SHALL keep it so.

#### Scenario: A tagged gate selects its tests

- **WHEN** the quality graph's `selection-matrix` gate selects tests by name
- **THEN** its pattern SHALL match no test of the acceptance package's untagged files

#### Scenario: A new acceptance test is added

- **WHEN** a top-level test is added to the acceptance package without calling `t.Parallel`
- **THEN** the repository's lint SHALL refuse it unless the test calls `t.Setenv` or `t.Chdir`, or names its reason in a
  `nolint:paralleltest` directive

#### Scenario: The proof's gates divide the quality graph

- **WHEN** the proof's gates are declared
- **THEN** each gate of the quality graph SHALL run in exactly one of them
- **AND** a gate name that the quality graph does not declare SHALL be refused before any command runs

#### Scenario: The selection tests run beside the native test attempt

- **WHEN** a full proof reaches its test gates
- **THEN** the exhaustive selection tests SHALL run in their own gate, which writes no file that another gate reads, at
  the same time as the native Go test attempt
- **AND** the static gate SHALL NOT run them
