## Why

The repository takes every declared input at its latest stable release that its 24-hour release age admits. A sweep on
2026-11-30 between 08:39 and 08:46 CST at dev `cb1ef4c32` found two moves: `jdx/mise-action` v5.4.0, which the
previous refresh held because it was then under 24 hours old, and the Renovate image, which that refresh held because
its datasource gives no timestamp and the host keeps one Renovate image.

## What Changes

- `jdx/mise-action` v5.3.0 to v5.4.0 in the CUE authority's `actions`, by its release commit; the GitHub workflows are
  generated again. The action now runs the Mise binary it verified, by its absolute path.
- The Renovate image 44.239.1 to 45.3.2 in `vars.renovate_image`, by its index digest: the image that
  openai-responses-proxy pins since 2026-11-29, so the host keeps one Renovate image.
- Held, with the reason in the design: Renovate 45.4.0 and the Mise 2026.11.15 release and image.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The refresh applies the accepted supply rules and changes none, so this Change declares `skip_specs: true`.

## Impact

`.config/ci/pipeline.cue` and the GitHub workflows generated from it, and `.config/mise/config.toml`.

- **Authority boundary:** each pin stays with its one declared owner.
- **Non-goals:** the held releases; any change of a supply rule.
