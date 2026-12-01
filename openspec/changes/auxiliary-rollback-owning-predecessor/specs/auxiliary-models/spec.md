## REMOVED Requirements

### Requirement: The previous release keeps every auxiliary setting as written

**Reason**: The previous published release owns the auxiliary settings itself since 0.14.0 and returns them after a
rollback when the restored configuration declares no auxiliary family.
**Migration**: None; the requirement that replaces it states the rollback to a release that owns the settings.

## ADDED Requirements

### Requirement: The previous release returns the auxiliary settings after a rollback

AIGW SHALL record each auxiliary setting that it owns in the record of newly owned settings beside the client file,
which the previous published release reads as its own. Release acceptance SHALL roll the program back to that release
with every auxiliary setting written and a configuration without `auxiliary` restored.

#### Scenario: The previous release synchronizes after a rollback

- **GIVEN** the newer program wrote `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` for Claude Code and the three slots for
  Hermes, and a configuration without `auxiliary` was then restored
- **WHEN** the program is rolled back to the previous release and that release synchronizes
- **THEN** the synchronization SHALL succeed with Claude Code and Hermes enabled
- **AND** the previous release SHALL find the variable and the slots its own and return them to what they held
  before AIGW wrote them.

#### Scenario: The newer program returns

- **WHEN** the newer program is activated again and synchronizes with the same configuration
- **THEN** the variable and the slots SHALL stay as the previous release returned them.
