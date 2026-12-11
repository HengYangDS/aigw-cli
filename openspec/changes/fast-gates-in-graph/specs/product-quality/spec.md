## ADDED Requirements

### Requirement: The quality graph declares the gates a lane runs before each commit

The quality graph SHALL mark each gate that a lane runs before each commit: a gate that ends within seconds and reads
no file that another gate writes. One repository command SHALL run exactly the marked gates, in the graph's order,
after validating the graph. No caller SHALL need a list of its own to know which gates those are.

#### Scenario: A lane runs the fast gates

- **WHEN** a lane runs the repository's fast-gate command
- **THEN** every gate that the quality graph marks fast SHALL run, in the graph's order, and no other gate
- **AND** a gate that is removed from the graph or loses its mark SHALL no longer run, with no change outside the
  repository

#### Scenario: The fast-gate command is given an argument

- **WHEN** the fast-gate command receives any argument
- **THEN** it SHALL refuse with its usage before any gate runs
