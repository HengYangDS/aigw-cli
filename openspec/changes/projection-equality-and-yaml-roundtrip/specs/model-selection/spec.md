## MODIFIED Requirements

### Requirement: Retry budgets keep guarded recovery

A retry-budget change SHALL use the guarded transaction and native recovery of selection. An edit made outside
AIGW SHALL remain a client configuration conflict, and AIGW SHALL NOT silently lose a declared budget or require
a field to be deleted by hand.

#### Scenario: A managed budget was changed outside AIGW

- **WHEN** a native budget differs from what AIGW last wrote - **THEN** sync and selection previews SHALL report
  a Codex configuration conflict without presenting it as a TOML syntax error - **AND** SHALL preserve the
  external edit and owned state.

#### Scenario: A budget change fails after it is saved

- **WHEN** writing the client configuration fails after the budgets were saved - **THEN** compensation SHALL
  restore exact unchanged owned preimages - **AND** SHALL preserve newer external edits and report incomplete
  compensation.

#### Scenario: A rollback restores an earlier retry budget

- **WHEN** a configuration rollback restores a retry budget that the client's file still holds the newer value
  of - **THEN** the rollback and its preview SHALL report that client's configuration as changed - **AND** the
  rollback SHALL reconcile the client's native provider table to the restored budget.
