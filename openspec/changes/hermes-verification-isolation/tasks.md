## 1. Verification home

- [x] 1.1 Resolve the configured installation's selected generation from Hermes's records and refuse, before
      starting Hermes, when it is absent, missing or outside the install; unit tests cover each refusal.
- [x] 1.2 Copy the selected generation into the home, cloning files where the file system can, and remove it
      with the home; a unit test shows the copy's tree and modes and no link into the source.
- [x] 1.3 Read the launcher's runtime command and refuse one that is not a Hermes start-up command; unit tests
      cover a valid command and each refusal.
- [x] 1.4 Replace the borrowed home with the named install-state folder and the copy, and delete the borrowing
      code and its tests; a unit test shows the home holds no link into a native data root.
- [x] 1.5 Refuse, before the copy, a Hermes whose install stamp records no release of 0.23.5 or later, and two
      installations of one data root that record the checkout; unit tests cover each refusal.

## 2. Verification run

- [x] 2.1 Start every probe and the gateway stop with the copy's interpreter, the reported command and
      `HERMES_INSTALL_STATE_DIR`, which also joins the removed parent-session variables; the adapter's
      verification tests pass with the new command shape.
- [x] 2.2 Move the release journey's isolated Hermes onto the same construction; its build-tagged files compile.
- [x] 2.3 Record the fix under `[Unreleased]` in `CHANGELOG.md`; the changelog validation passes.
- [x] 2.4 Lay out the installed Hermes of every test that verifies Hermes through the one fixture
      `internal/adapter/hermes/hermestest`, with fake launchers that report their start-up command and a release
      journey fake that refuses any probe outside the reported command; the tests of `./internal/...`,
      `./tools/release/...` and the release journey's native resource cases pass.

## 3. Evidence

- [x] 3.1 A native test, built with `native_hermes`, runs the real installed Hermes through the new home with an
      interrupted-update marker in a synthetic checkout and shows the operator-side install unchanged.
- [x] 3.2 One `aigw check --depth client` of a build of the lane head on this host reports Hermes ready, and the
      operator's environments, selection records and checkout markers are identical before and after.
- [x] 3.3 One independent review of the whole Change is answered in code or in this design.
