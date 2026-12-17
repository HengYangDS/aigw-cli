## ADDED Requirements

### Requirement: A runnable next_action is safe to run as written

A command line offered as `next_action` SHALL consist of words that the platform's shells pass through
unchanged. When a model name or another value would need quoting in a shell, the step SHALL NOT appear in
`next_action`; it SHALL appear in `next_detail` with a placeholder for the value instead.

#### Scenario: A model name needs shell quoting

- **WHEN** a recommended or selected model's name contains a character that the platform's shells would
  interpret, such as `$`, `(`, a space or a newline
- **THEN** `next_action` SHALL be absent
- **AND** `next_detail` SHALL carry the step with a placeholder, such as
  `aigw use <client> <provider/model>`

#### Scenario: A fix names a model that needs quoting

- **WHEN** a check fails for a model whose name would need quoting in a shell
- **THEN** `next_action` SHALL be absent
- **AND** `next_detail` SHALL carry `aigw model show <provider/model>`
