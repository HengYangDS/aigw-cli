## MODIFIED Requirements

### Requirement: A selection commits in one guarded transaction

`aigw use` SHALL validate any Token it needs and add any model or protocol in
the same transaction as the selection, through the shared credential and
synchronization owners. A failure or cancellation before commit SHALL undo
only that attempt's writes, except a Token and its backend choice that
`secret-storage`'s "A Token stays while a client file may still read it" keeps,
and a rendering failure after commit SHALL NOT undo the committed configuration
or credentials.

#### Scenario: Selection fails after Token storage

- **WHEN** writing a client configuration file or the configuration fails
- **THEN** unchanged credential postimages and a newly saved automatic backend
  choice SHALL be compensated, except a Token, and the backend choice that
  holds it, that `secret-storage`'s "A Token stays while a client file may
  still read it" keeps
- **AND** any compensation error SHALL remain visible with the original failure.

#### Scenario: A selection that adds a model fails

- **WHEN** `aigw use` adds a model and then fails before commit
- **THEN** the configuration SHALL hold neither the model nor the selection.

#### Scenario: A selection needs a missing Token

- **WHEN** the selected model's provider has no Token
- **THEN** `aigw use` in a terminal SHALL prompt for it and store it only after
  the validation that `secret-storage` requires
- **AND** without a terminal it SHALL refuse, and with `--dry-run` report the
  Token as missing, without prompting, as `command-line` requires.

#### Scenario: Re-select the active model

- **WHEN** the selected model, client configuration files and required
  credential already match
- **THEN** selection SHALL succeed as an observable no-op
- **AND** SHALL NOT rewrite files, credentials or the verified snapshot.
