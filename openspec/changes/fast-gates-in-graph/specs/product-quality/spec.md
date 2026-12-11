## ADDED Requirements

### Requirement: The quality graph declares the gates a lane runs before each commit

The quality graph SHALL mark the gates that a lane runs before each commit. One repository command SHALL validate the
graph and then run exactly the marked gates, in the graph's order, naming each gate before it runs. The graph's
validation SHALL refuse a graph that marks no gate, or that marks a gate only the source check runs.

#### Scenario: A lane runs the fast gates

- **WHEN** a lane runs the repository's fast-gate command
- **THEN** every gate that the quality graph marks SHALL run, in the graph's order, and no other gate
- **AND** the output SHALL name each gate before it runs

#### Scenario: A gate loses its mark

- **WHEN** a gate is removed from the quality graph or loses its mark
- **THEN** the fast-gate command SHALL no longer run it

#### Scenario: The graph marks no usable gate

- **WHEN** the quality graph marks no gate, or marks a gate that only the source check runs
- **THEN** the graph SHALL be refused before any gate runs

#### Scenario: The fast-gate command is given an argument

- **WHEN** the fast-gate command receives any argument
- **THEN** it SHALL refuse with its usage before any gate runs
