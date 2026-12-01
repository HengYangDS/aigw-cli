## Context

The proposal gives the incident and the scope. This design records the facts the decisions rest on and the
decisions. Facts about Hermes were read from the installed Hermes `v0.23.5-2-ge7803cef6d`; the evidence, a
throwaway reproduction and the comparison of four options are in the main checkout's
`build/evidence/hermes-env-incident-20261201/` (`README.md`, `design-study.md`, `repro/repro.py`).

### Facts

- **Selection is replaced, not written through.** Hermes writes `facts.json` with a temporary file and
  `os.replace` (`pm/filesystem.py`, `durable_write_bytes`). A sync in a home that links `facts.json` replaces the
  link with a private selection.
- **Collection trusts the running home's leases.** `collect_generations` (`hermes_cli/runtime_state.py`) removes
  every generation that is unselected, older than a day and unleased, and derives the lease folder from the path
  it iterates (`lease_dirs`), so from a linking home it sees none of the operator's leases. With AIGW's layout,
  the reproduction removed the operator's selected and leased generations. Linking `leases` as well still
  removed the selected generation when no operator process held a lease on it (design study, experiment M-1).
- **The lazy-install opt-out does not cover repair.** `prepare_launch` (`hermes_cli/venv_sync.py`) returns early
  on `HERMES_DISABLE_LAZY_INSTALLS`; `recover_if_needed` (`hermes_cli/_early_recovery.py`) does not read it, and
  repairs and then collects when the checkout holds `.update-incomplete` or `.lazy-refresh-incomplete`, or the
  selected environment is missing. A borrowing home also deletes or counts those checkout markers (M-2).
- **Hermes documents a launcher contract for this.** `HERMES_INSTALL_STATE_DIR` names a folder that stands in
  for `installs/<key>`; Hermes then reads nothing from it at start, repairs, selects and builds nothing, and
  refuses dependency changes. A launcher that is not a Hermes process "uses an interpreter it controls"
  (`website/docs/reference/environment-variables.md`; `pm/environments.py`, `named_install_state_dir`; tests in
  `tests/pm/test_named_install_state.py`). The store Python refuses to start under it (no committed environment);
  a venv interpreter starts (M-3). The variable first appears in v0.23.5 (commit `4f676af2cf`, 2026-11-24);
  v0.23.4 does not read it. Hermes records its release in the checkout's `install-stamp.json` (`baseVersion`),
  the only source its own version report reads (`hermes_cli/__init__.py`).
- **The launcher reports its own command.** `<launcher> --print-runtime-command -- <args>` prints a JSON array
  `[python, -I, -c, <bootstrap>, args…]` and is documented as the "machine boundary for consumers holding the
  exact published launcher" (`hermes_cli/_launchers.py`). Its bootstrap inserts the checkout path first on
  `sys.path`, as `sys.path.insert(0, '<checkout>')` on POSIX.
- **Hermes records which checkout an install serves** in `installs/<key>/inputs/.project-root`
  (`pm/install_states.py`). A checkout at `<root>/hermes-agent` belongs to the data root `<root>`
  (`pm/environments.py`, `owning_home_root`).
- **Measured, 2026-12-01 13:08 to 13:12.** A clone of the selected generation (444 MB, 21,367 files) took 4.93 s
  with `cp -c -R` and used no measurable disk on APFS. Started as below, Hermes answered `--version` and one real
  turn (12.7 s, `AIGW_OK`); the gateway it started inherited the named folder and ran on the copy; `gateway stop`
  stopped it. The operator's environments, every `facts.json`, the checkout markers and the operator's gateway
  were unchanged. The named folder held only `bootstrap/`.
- **Measured, 2026-12-01 16:29 to 16:30.** The native test of task 3.1 passed in 13.6 s on the generation then
  selected. With `HERMES_INSTALL_STATE_DIR` removed and downloads blocked, the same test failed: Hermes counted a
  repair attempt in both checkout markers.
- **Measured, 2026-12-01 16:41 to 16:42.** `aigw check hermes --depth client` of a locally signed build of
  lane head `12e906f7f` reported Hermes ready in 45 s. The operator's selection records, generations, leases, locks and
  checkout markers were identical before and after, and the disposable home was removed.
- **Measured, 2026-12-01 17:09 to 17:10, after the review.** The same check of reviewed head `39e3170dc` reported
  Hermes ready in 94 s, with the operator's installation state identical before and after and the home removed.

## Goals / Non-Goals

Goals: no Hermes command started by AIGW verification or by the release journey can delete, replace or
reselect anything in the operator's Hermes data root; verification still runs the operator's checkout on the
operator's selected dependency set. Non-goals: changing Hermes; verifying Hermes's own start-up maintenance.

## Decisions

### D1: A named install-state folder, no links

Facts: the four above on selection, collection, repair and the launcher contract. Decision: the verification home
holds no link into a native data root; every probe runs with `HERMES_INSTALL_STATE_DIR=<home>/install-state` in
addition to today's variables, and `HERMES_INSTALL_STATE_DIR` joins the parent-session variables that AIGW
removes from the inherited environment. Alternatives: linking `leases` too (leaves the unleased selected
generation open, M-1 D); Hermes's borrowed launch with no links (builds a fresh 444 MB environment per run, tests
another environment, still consumes the checkout markers, and does not start under the lazy-install opt-out).
Trade-off: the probe no longer exercises Hermes's start-up maintenance, which must not run against the operator's
install from a disposable home.

### D2: The interpreter is a private copy of the selected generation

Facts: the store Python refuses under a named folder; AIGW cannot take Hermes's leases without reimplementing
their layout. Decision: copy the selected generation (the parent folder of the recorded `venv`) into the home,
preserving symbolic links and file modes, cloning each regular file where the file system offers a clone
(`clonefile` on darwin, `FICLONE` on Linux) and copying it otherwise; run its `venv/bin/python`. Every folder of
the copy is private to the owner, so a source folder without write permission cannot keep the home from being
removed. Building the home, the copy included, and running the probes each have their own one-minute bound, and
the copy stops with its bound. Alternative: run the operator's environment directly (no lease, so the operator's
own collection may remove it mid-run). Trade-off: about 5 s on APFS; elsewhere a full copy, see the risks.

### D3: The command comes from the launcher, the selection from Hermes's records

Decision: run `<program> --print-runtime-command -- <args>` once per verification with the verification
environment, require a JSON array of at least four strings whose fourth names the checkout as
`sys.path.insert(0, '<absolute path>')`, and start each probe with the copy's interpreter followed by the
remaining elements and the probe's arguments. The install is the one, under the configured home's data root and
then under the checkout's parent, whose `inputs/.project-root` names the checkout; its `facts.json` names the
selected `venv`, which must lie inside that install's `environments` and hold `pyvenv.cfg`. Two installs of one
data root that record the checkout refuse rather than choose. Anything else refuses before Hermes starts, naming
Hermes's own repair. Alternative: compute Hermes's install key (a hash of the checkout path): another Hermes
internal to keep in step, and no better than the record Hermes writes for this.

The checkout's install stamp must record release 0.23.5 or later; an older release, an unreadable stamp or a
version that is not plain semantic versioning refuses before the copy, naming Hermes's update. An older Hermes
would ignore the named folder and repair from the home, so verification must not start it. Alternative: read
`pm/environments.py` for the variable's name: a test of Hermes's source text instead of its own version record.

### D4: One construction for AIGW and the release journey

`CreateVerificationHome` takes the configured target and the program and returns the home with the command and
environment to start Hermes in it. The journey's isolated Hermes uses it for its own Hermes commands, so no
Hermes process of the journey runs from a home that links into a data root either. The selector-only profiles and
member links of the old home go: a process with a named folder neither syncs nor checks a dependency union.

The tests share one fixture for the same reason. Every test that verifies Hermes, in the adapter, the adapter
registry, the command acceptance tests and the release journey, lays out the installed Hermes through
`internal/adapter/hermes/hermestest`: a checkout with its install stamp and one installation whose records select a
generation. Their fake launchers answer `--print-runtime-command --` with that checkout, named as Python writes a
string literal. The release journey's fake is strict, because it is the one end-to-end test of the command shape on a
real process: its launcher answers only that query, and the generation's interpreter, a link to the fake client
program, answers as Hermes only when it lies in the verification home and runs behind the bootstrap that names the
journey's checkout. Its protected inventory records each link with its target and refuses one that leaves the tree.
The first proof of the archive head found four groups of tests still starting a fake Hermes that answered no launcher
query; the review of the fixture found the journey's fake too lenient to show where probes ran, and its second round
found that a probe on the operator's own generation, or a version asked of the launcher, still passed. All are
answered here.

## Risks / Trade-offs

- A Hermes release that changes the runtime command's shape or the install records makes verification refuse,
  not misbehave; the refusal names the cause.
- Hermes's own start-up repair in a borrowing home acting on the owner's markers is a Hermes defect; a draft
  report is in the design study and is posted only with the owner's agreement.
- The installed Hermes puts back a checkout that a killed `hermes update` left half-moved
  (`restore_interrupted_pull`) in the launcher query and again at each start through `hermes_bootstrap`, with or
  without the named folder, then relaunches, as every start of the operator's Hermes does. It acts only when that
  update's owner is gone and the checkout is still at the pre-update commit, restores only files git wrote, and
  touches no environment, selection, lease or dependency marker. AIGW learns the checkout from the launcher's
  answer, so it cannot refuse beforehand; the operator's next launch would make the same restore.
- The copy's interpreter maps Hermes's packages to the source generation's workspace through its editable
  finder, which Python consults after the module path. The checkout comes first on that path, so the probe
  imports from the checkout; a module found only through the finder would be read from the operator's
  generation, and if Hermes collected that generation mid-run the import would fail and verification would
  report Hermes not ready (unmeasured). Bytecode that Python writes beside the sources it imports lands where
  those sources are, as in any start of the operator's Hermes; the native test leaves bytecode caches out of its
  comparison.
- On Linux, and on darwin when the temporary folder lies on another volume than the data root, every file is
  copied, about 444 MB per check, and where the temporary folder is a tmpfs the copy is held in memory for the
  check (unmeasured). The operator chooses the place through `TMPDIR`.
- A Hermes without installation records, such as a sealed desktop bundle or a Nix package, refuses, as the
  borrowing home did; its refusal names Hermes's repair, which does not apply to those installs.
