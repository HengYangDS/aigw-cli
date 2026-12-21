# ERNIE 5.1 Window Re-read, 2026-12-21

## Why

The shipped team file declares 128,000 tokens for ERNIE 5.1, the only one of the seven declared families below
the default whose vendor page could not be read again on December 21. The built-in fetch of the Baidu Qianfan
model list returned no data within 30 seconds; read through Jina Reader, the page gives the same figure. The
accepted requirement "The shipped team file declares a window only below the default" asks the dated
qualification evidence to name each declared family's source, so the re-read is recorded there.

## What Changes

- Add a "December 21: ERNIE 5.1 window re-read" section to `docs/research/provider-model-qualification.md`,
  before the December 20 section: the Baidu Qianfan model list, read through Jina Reader, gives `ernie-5.1` a
  context length of 128k, a maximum input of 119k and a maximum output of [1, 65536] tokens, so the 128,000
  declared on November 22 stands. The same day the installed AIGW 0.19.0 passed `aigw check codex --model
  aihubmix/ernie-5.1 --depth model` and `tools/team qualify aihubmix/ernie-5.1` at the client depth.
- Change nothing else: `manifests/curation.toml`, `manifests/team.toml` and the product keep the family and its
  declared window.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change records evidence for the accepted requirement "The shipped team file declares a window only
below the default" and changes no behavior, so this Change declares `skip_specs: true`.

## Impact

The qualification evidence document gains one dated section; the shipped team file, the curation declaration and
the released program do not change.

- **Authority boundary:** the vendor page is the authority for the window; the document records what was read and
  when, beside the November 22 record it confirms.
- **Non-goals:** changing any declared window, any family or the qualification rules; re-reading another vendor's
  page.
