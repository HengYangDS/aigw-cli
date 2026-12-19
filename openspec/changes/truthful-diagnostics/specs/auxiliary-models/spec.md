## MODIFIED Requirements

### Requirement: Hermes compresses on the auxiliary model only when its window holds the threshold

AIGW SHALL write `auxiliary.compression` only when the auxiliary model's declared context window is at least the
selected model's compression threshold, at the ratio in the file's `compression.threshold` or Hermes's default when
the file sets none.

#### Scenario: The auxiliary model's window is below the compression threshold

- **WHEN** the auxiliary model's declared context window is smaller than the selected model's compression
  threshold at Hermes's default ratio
- **THEN** AIGW SHALL write `approval` and `title_generation` and leave `compression` as the file holds it
- **AND** `auxiliary_detail` SHALL give both numbers
- **AND** the withheld message SHALL name the selected auxiliary model, its window in tokens and the slot's
  threshold in tokens.

#### Scenario: The threshold is a YAML alias

- **WHEN** the file writes `compression.threshold` as an alias to a scalar anchor
- **THEN** AIGW SHALL read the anchor's value as the threshold and apply the same comparison.
