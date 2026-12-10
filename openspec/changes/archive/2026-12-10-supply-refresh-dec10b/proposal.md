## Why

The repository takes every declared input at the latest stable release that its 24-hour release age admits. The owner
chose on 2026-12-10 at about 06:45 CST to land the Node security release first and the rest in the next round; the
previous Change `supply-refresh-dec10` took Node, glab and `x/sys`. A sweep at `dev 046223023` at 11:22 CST found
only Codex 0.175.0 past the age among the candidates it held, plus Hermes v1.0.0, a major release that needs the
native-client acceptance in its own Change (design.md).

## What Changes

- Codex 0.174.0 to 0.175.0 in `.config/ci/pipeline.cue`, with the GitHub native jobs regenerated from it. `.gitlab-ci.yml` is regenerated too and stays byte-identical: its native jobs name no client pin.
- Held for the next round, with the reason in the design: the Mise image 2026.12.6, golangci-lint v2.16.0,
  `golang.org/x/crypto` v0.61.0, `golang.org/x/term` v0.49.0, `golang.org/x/tools` v0.54.0, `tar` 8.1.6,
  `js-yaml` 5.6.0, glab 1.138.0 and the Renovate image 45.25.3, each under the age at the sweep.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The refresh applies the accepted supply rules and changes none, so this Change declares `skip_specs: true`.

## Impact

`.config/ci/pipeline.cue` and the `.github/workflows/` and `.gitlab-ci.yml` files generated from it.

- **Authority boundary:** the CUE authority declares the native clients; each peer's pipeline is a projection.
- **Non-goals:** Hermes v1.0.0, which needs native-client acceptance; a change of any supply rule; the supply of
  openai-responses-proxy, which its own session owns.
- No product behavior changes, so no changelog entry. Codex 0.175.0 deprecated `-c`/`--config` for non-legacy keys;
  AIGW passes only keys on its frozen legacy list, and a real client check at depth `client` passed with 0.175.0
  installed (design.md).
