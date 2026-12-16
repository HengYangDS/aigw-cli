## ADDED Requirements

### Requirement: A Token stays while a client file may still read it

When a command that stored a provider Token fails, it SHALL keep that Token,
the automatic backend choice that holds it and the credential entrypoint while
a client file that it could not restore may still call the entrypoint and the
configuration that the entrypoint reads names the Token's provider, and SHALL
say that it kept the Token. Any other failure SHALL remove the Token that the
command stored.

#### Scenario: A client file cannot be restored after a Token was stored

- **GIVEN** `aigw setup` or a client selection has stored a provider Token
- **WHEN** a client projection fails and that client's file cannot be restored
- **AND** the configuration after the failure names the Token's provider
- **THEN** the provider Token and the credential entrypoint SHALL both remain
- **AND** the error SHALL say that the Token was kept because a client file
  may still read it, and SHALL NOT say that credentials were rolled back.

#### Scenario: A failure leaves no client file that reads the Token

- **GIVEN** `aigw setup` or a client selection has stored a provider Token
- **WHEN** the command fails and every client file it touched was restored,
  none was written, or the configuration it restored does not name the
  Token's provider
- **THEN** the command SHALL remove the Token it stored.

### Requirement: The credential command writes no Token to a terminal

`aigw credential <client> <fingerprint>` SHALL write the Token only to a
standard output that is not an interactive terminal. On a terminal it SHALL
refuse before it reads the configuration or a Token, and SHALL name
`aigw check <client> --depth local` as the way to inspect the credential.

#### Scenario: A person runs the credential command in a terminal

- **WHEN** `aigw credential <client> <fingerprint>` runs with its standard
  output on an interactive terminal
- **THEN** it SHALL write no Token and exit non-zero
- **AND** its error SHALL name `aigw check <client> --depth local`
- **AND** it SHALL read neither the configuration nor a Token.

#### Scenario: A client reads the credential command through a pipe

- **WHEN** a client starts the credential command with its standard output on
  a pipe or a file
- **THEN** the command SHALL return the Token as `projection-format`'s
  "Credential commands match a provider endpoint" states.
