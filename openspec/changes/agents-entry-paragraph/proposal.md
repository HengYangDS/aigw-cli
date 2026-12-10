## Why

ETHOS's repository paradigm declares one paragraph that every governed agent entry opens with: the reading path
ETHOS supplies, the owner of Change intent, and the write-admission rule. It names `AGENTS.md` as the document that
carries it (`agents_entry` and `agent_entry_document` in the installed runtime's `contracts/paradigm/paradigm.toml`,
read on 2026-12-10). AIGW's `AGENTS.md` does not open with that paragraph, and the installed runtime's paradigm
report names the obligation `agents-entry` on it. Its section "Governance entry" says much of the same in its own
words, which `repository-organization`'s "Repository declarations follow the shared paradigm" forbids: the
repository does not restate a policy the shared paradigm owns.

## What Changes

- `AGENTS.md` opens, after its title, with the declared paragraph verbatim.
- "Governance entry" drops the sentences that paragraph now carries (run `ethos status --json`, follow the guidance
  it reports, obtain a passing `ethos lane prewrite`) and keeps what is AIGW's own: which installation
  `ethos/runtime/CURRENT` selects, the quality policies in `.config/checks/`, and where local Skills and runtime
  assets live.
- `CHANGELOG.md` records the change.

No product behavior changes. The metadata sets `skip_specs: true`: `repository-organization`'s "Repository
declarations follow the shared paradigm" already states the behavior, and no accepted requirement states the content
of `AGENTS.md`.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- None.

## Impact

`AGENTS.md` and `CHANGELOG.md`. No code, command, schema or client file changes; rollback is the previous text.
