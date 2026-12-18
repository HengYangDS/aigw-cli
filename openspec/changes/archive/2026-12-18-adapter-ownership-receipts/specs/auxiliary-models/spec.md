## MODIFIED Requirements

### Requirement: Claude Code's client check runs its auxiliary model

A client-depth check of Claude Code whose settings name its auxiliary model SHALL run Claude Code once on its
`haiku` alias and confirm that the request names the auxiliary model. Its result SHALL name the Claude Code version
that it ran.

#### Scenario: The alias reaches the auxiliary model

- **GIVEN** Claude Code's auxiliary model is `dmxapi/claude-haiku-5-5`
- **WHEN** a person runs `aigw check claude --depth client`
- **THEN** the check SHALL pass only when Claude Code's request on `haiku` names `claude-haiku-5-5`
- **AND** its result SHALL name the Claude Code version.

#### Scenario: The settings name another model for the alias

- **GIVEN** the settings' `env.ANTHROPIC_DEFAULT_HAIKU_MODEL` holds the user's model, or an earlier auxiliary model
  that `aigw sync` replaces
- **WHEN** a person runs `aigw check claude --depth client`
- **THEN** the check SHALL NOT fail for the alias, and its scope SHALL say that the alias was not run
- **AND** `auxiliary_detail` SHALL name the variable.

#### Scenario: A metadata warning names the auxiliary model

- **WHEN** the alias's output warns that metadata for the auxiliary model fell back to fallback metadata
- **THEN** the alias check SHALL fail, naming the auxiliary model.
