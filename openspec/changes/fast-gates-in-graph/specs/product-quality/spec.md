## ADDED Requirements

### Requirement: The quality graph declares the gates a lane runs before each commit

The quality graph SHALL mark the gates that a lane runs before each commit. One repository command SHALL validate the
graph and then run exactly the marked gates, in the graph's order, naming each gate before it runs and naming a gate
that fails. The graph's validation SHALL refuse a graph that marks no gate, or that marks a gate the quality command
does not run.

#### Scenario: A lane runs the fast gates

- **WHEN** a lane runs the repository's fast-gate command
- **THEN** every gate that the quality graph marks SHALL run, in the graph's order, and no other gate
- **AND** the output SHALL name each gate before it runs

#### Scenario: A fast gate fails

- **WHEN** a marked gate fails
- **THEN** the command SHALL fail naming that gate, and the gates after it SHALL NOT run

#### Scenario: The graph marks no usable gate

- **WHEN** the quality graph marks no gate, or marks a gate the quality command does not run
- **THEN** the graph SHALL be refused before any gate runs

#### Scenario: The fast-gate command is given an argument

- **WHEN** the fast-gate command receives any argument
- **THEN** it SHALL refuse with its usage before any gate runs
