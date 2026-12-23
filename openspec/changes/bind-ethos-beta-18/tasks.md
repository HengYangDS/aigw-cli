## 1. Pin and declaration

- [x] 1.1 Pin `github:HengYangDS/ethos` at `0.2.0-beta.18` in `.config/mise/config.toml`
      and regenerate `mise.lock`. Done when the lock's ETHOS entries name beta.18 on the
      three platforms with checksums and provenance, no other tool entry changed, and
      `mise install --locked` installs beta.18.
      Evidence: `mise lock github:HengYangDS/ethos` rewrote only the ETHOS entry (3 platforms;
      checksums `a1ffbb2a…`, `a98b63f0…`, `779eacf6…`); `mise install --locked` reported all tools
      installed; the runtime at `dcb52b87…` reports `0.2.0-beta.18`.
- [x] 1.2 Declare `[screen] modules` in `.ethos/profile.toml` for the files the beta.18
      paradigm scan reports, and add the `screen-surface` anchor to the design owner
      document if the scan asks for it. Done when the scan reports no screen gap for
      declared modules and `ethos status` passes.
      Evidence: the beta.18 scan reports no `screen-output` or `structured-logging` entry and no
      design-owner gap (42 `report_only` entries: 24 positive-contract, 15 decision-record-form, 2
      release-age, 1 pipeline-proof), so no `[screen]` section is declared; `ethos status` passes.
- [x] 1.3 Rebind the repository runtime to beta.18 through the product's own activation
      route and record its rollback digest. Done when `ethos --version` reads
      `0.2.0-beta.18` and the state store carries the beta.18 schema.
      Evidence: `ethos hook install --runtime <dcb52b87… runtime> --reason …` wrote the successor
      receipt `.git/ethos/receipts/runtime-selection/0.2.0-beta.15.json`; `CURRENT` names `dcb52b87…`,
      `ROLLBACK` keeps `fda39382…` (beta.15). `ethos --version` reads `0.2.0-beta.18`. The lane lease
      moved from `agent:claude:task:48bd…` to `agent:claude:session:local_e860…` (generation 2) by
      `lane handoff transfer` under the beta.15 runtime and was bound by beta.18 `lane lease rebind`;
      the state store gained `lease_bindings`; `ethos status` passes.
- [x] 1.4 Record the pin in `CHANGELOG.md` under `[Unreleased]`.
- [x] 1.5 Keep the format gate's ownership fixture valid under beta.18. Done when
      `TestFormatGateRunsETHOSFormatOwnership` passes.
      Evidence: beta.18 narrows `official-openspec` to `openspec/config.yaml`, `openspec/specs/**` and
      `openspec/changes/*/.openspec.yaml`, so the test's official carrier moves from
      `openspec/changes/demo/design.md` to `openspec/specs/demo/spec.md`; the check's own repo gate
      already passed (`lane format: passed`).
- [x] 1.6 Answer the beta.18 scan's planned front-matter repairs. Done when
      `ethos lane repair-paradigm --apply` reports the repairs applied and the working tree
      holds only front-matter changes.
      Evidence: applied under `ETHOS_CHANGE=bind-ethos-beta-18`: 38 `docs/` files changed,
      36 insertions and 70 deletions, all front matter (`relations` and research `state`).

## 2. Verification

- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done when it exits
      0 and this task names the head and counts.
      Evidence: passed on `ebb0f155` under ticket `check-bind-ethos-2` (queued
      2026-12-23T03:03:50Z, admitted 03:04:01Z, released 03:14:50Z, rc0); statement coverage
      95.14% (24457/25707, required > 95.12%); `dependencies:check` exit 0. The first check on
      `5413a8a9` failed only `TestFormatGateRunsETHOSFormatOwnership`, fixed in `ebb0f155`.
- [x] 2.2 Read one independent review of the whole Change by a reviewer that has not seen
      it, and answer each finding in code or in `design.md`. Done when the review is
      recorded and the findings are answered.
      Evidence: reviewer `a99c65b1467d7f093` read `a3d8d86d5..8c88f9eb8` and returned request
      changes (two findings: the Change claimed a `[screen]` profile declaration the scan does
      not need; the deferred front-matter repairs were neither applied nor recorded), then
      read `8c88f9eb8..2a9cef450` and found one wording point (only beta.15 asked for the
      repairs before the next pin move, and its ETHOS answer was unrecorded), answered in
      `f88e597bc`, and approved `a3d8d86d5..f88e597bc`.
- [ ] 2.3 Run the full proof on the archive head and publish the Change to `dev` and
      `main`. Done when the proof passes, the lane lands and both peers name the head.
