## Why

On 2 December 2026 the owner decided that every governed changelog's preamble names Keep a
Changelog and Semantic Versioning by name with unversioned links, in one sentence ETHOS declares
once, and that no entry records a switch of format version. ETHOS 0.2.0-beta.14 holds that sentence
in its repository paradigm and reports a `changelog-preamble` gap. This repository's preamble names
both conventions with unversioned links but in its own words ("This chronicle follows … and …"), so
the report names the gap on every head.

## What Changes

- The Changelog's preamble states the one sentence ETHOS declares — `The format follows
[Keep a Changelog](https://keepachangelog.com/), and versions follow
[Semantic Versioning](https://semver.org/).` — in place of "This chronicle follows … and …".
  The repository's own paragraphs about headings, tags and publication proof stay as they are; the
  requirement keeps local sentences around the declared one.
- No released entry is rewritten.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The changelog's structure, its entries and the CLI's behaviour stay as they are; only the
preamble's wording changes, so `.openspec.yaml` sets `skip_specs: true`.

## Impact

`CHANGELOG.md` alone. No source, test, gate or CI file changes. `tasks.md` is the sole progress
ledger.

Out of scope: the format version the repository follows (the paradigm owns it), the released
entries, and every other governed repository's preamble.
