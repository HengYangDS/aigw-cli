## MODIFIED Requirements

### Requirement: Hermes compresses on the auxiliary model only when its window holds the threshold

AIGW SHALL write `auxiliary.compression` only when the auxiliary model's declared context window is at least the
selected model's compression threshold, at the ratio in the file's `compression.threshold` or Hermes's default when
the file sets none.

#### Scenario: The auxiliary model's window is below the compression threshold

- **WHEN** the auxiliary model's declared context window is smaller than the selected model's compression
  threshold at Hermes's default ratio
- **THEN** AIGW SHALL write `approval` and `title_generation` and leave `compression` as the file holds it
- **AND** `auxiliary_detail` SHALL give both numbers.

#### Scenario: The threshold is a YAML alias

- **WHEN** the file writes `compression.threshold` as an alias to a scalar anchor
- **THEN** AIGW SHALL read the anchor's value as the threshold and apply the same comparison.

### Requirement: A Hermes auxiliary slot that the user set stays the user's

A slot is the user's, and AIGW SHALL neither write nor record it, when it holds a `provider` other than `auto` or a
`model` that AIGW did not write. A slot that AIGW wrote and the user then changed SHALL be the user's from then on,
and SHALL NOT count as an outside edit. Withdrawal SHALL return each slot that AIGW wrote, and the user did not
change, to what it held before.

#### Scenario: The user pinned a slot to another model

- **GIVEN** `auxiliary.title_generation` names a local provider and model that AIGW did not write
- **WHEN** AIGW projects Hermes's configuration
- **THEN** the slot SHALL keep the user's values
- **AND** `auxiliary_detail` SHALL name the slot as the user's.

#### Scenario: The user changes a slot that AIGW wrote

- **GIVEN** AIGW wrote `auxiliary.approval`, and the user then pointed it at another model
- **WHEN** AIGW synchronizes or checks Hermes
- **THEN** the slot SHALL keep the user's values and AIGW SHALL report no outside edit
- **AND** a later withdrawal SHALL leave the slot as the user set it.

#### Scenario: A pin already equals the auxiliary route

- **GIVEN** `auxiliary.title_generation` already names the auxiliary route's provider and model, and AIGW's record does not name the slot as written
- **WHEN** AIGW projects or withdraws Hermes's configuration
- **THEN** the slot SHALL keep its values and SHALL NOT enter AIGW's record
- **AND** a slot supplied through a merge key or a shared anchor SHALL likewise stay the user's.
