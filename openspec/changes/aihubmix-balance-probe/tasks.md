## 1. Probe contract

- [x] 1.1 Add `diagnostic.Reads`, `diagnostic.TokenReport` with `Report.Token` as a pointer, and `diagnostic.GetJSON`;
      move DMXAPI onto them and pair each probe with its `Reads` in the registry behind `balanceprobe.Reads`. Done
      when the `balanceprobe` packages' tests pass, DMXAPI's unchanged apart from the report's shape.
- [x] 1.2 Add `internal/balanceprobe/aihubmix` with tests against a fake server: the documented request and header,
      the balance in dollars, `success: false`, HTTP 401, a response over the limit, and no token value in any error.
      Done when its tests pass and `balanceprobe.Supports("aihubmix")` is true.

## 2. Credentials and commands

- [x] 2.1 Require only the balance token in `secret`'s balance credential and in the environment backend, with
      `Exists` following the token's variable, and give the Keychain refusal's balance fix the user-ID condition.
      Done when the `secret` tests pass, including a token-only credential and a user ID without a token.
- [x] 2.2 Derive the user-ID rule of `aigw provider edit`, the balance variables and edit command of every fix,
      `aigw status`'s optional diagnostics row and whether `aigw provider balance` reads the Token from the probe's
      `Reads`; report a missing user ID for a probe that reads one as incomplete. Done when the provider and status
      packages' tests and command scripts pass for an AIHubMix and a DMXAPI provider.
- [x] 2.3 Report a balance without a Token quota as an information row and omit `token` from its JSON, with
      `schema_version` 3. Done when a test shows both for an AIHubMix provider and DMXAPI's output is unchanged
      apart from the version.

## 3. Team file and documents

- [x] 3.1 Declare `balance = { kind = 'aihubmix', base_url = 'https://aihubmix.com' }` for `aihubmix` in
      `manifests/team.toml`. Done when the team file's tests pass.
- [x] 3.2 Update `docs/concepts/product-concepts.md`, `docs/guides/team-rollout.md` and the changelog's Unreleased
      section. Done when they name the AIHubMix probe, the per-probe user ID and `schema_version` 3.

## 4. Verification

- [x] 4.1 A fresh review of this Change by a reviewer who has not seen it. Done when its findings are answered in the
      code or in this design. 2026-12-05 02:38: seven findings, all answered; the negative balance format in Risks.
- [x] 4.2 Pass `mise run check` on the lane head. `fef5d197b`, 2026-12-05 03:00: passed, statement coverage 95.73%.
