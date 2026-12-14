- [x] 1.1 Pin `uv` 0.13.15, `gh` 2.107.0 and
      `github:goreleaser/goreleaser` 2.20.6 in `.config/mise/config.toml`, then
      relock with `mise lock`. Done when the config names those versions, the
      lock carries them with their checksums, and `mise install --locked`
      succeeds. Done: the config and `mise.lock` name the three, and
      `mise install --locked` ran on the moved tree to exit 0 at
      2026-12-14T15:00:57Z with every tool already at its declared version.
- [x] 1.2 Move `charm.land/bubbletea/v2` to v2.3.0,
      `github.com/mattn/go-runewidth` to v0.0.33,
      `github.com/zalando/go-keyring` to v0.2.9 and
      `github.com/bits-and-blooms/bitset` to v1.30.0 through the Go resolver.
      Done when `go.mod` and `go.sum` name them and `go mod verify` succeeds.
      Done: `go.mod` names all four, `go.sum` is the resolver's own output, and
      `go mod verify` passed in check `c2` on `30cae533` for the first three;
      `bitset` moves with the third review's answer and the check on the final
      head verifies it.
- [x] 1.3 Move `@fission-ai/openspec` to 2.4.1 and the `tar` override scoped to
      it to 8.1.8. Done when `package.json` and `package-lock.json` name both
      and `npm ci` succeeds. Done: the manifest names 2.4.1 and 8.1.8; the
      `tar` entry changes only its version, resolved and integrity lines, while
      the same lock move also carries OpenSpec 2.4.1 and `skills` 1.9.1; and
      `npm ci` ran on the moved lock to exit 0 at 2026-12-14T15:00:59Z.
- [x] 1.4 Record the move in `CHANGELOG.md` under `[Unreleased]`. Done when the
      entry names the moved rows and the held releases. Done: the entry names
      the nine rows, the held Mise image, `mise-action`, `glab` and `prettier`,
      and the four deliberately admitted pins.
- [x] 2.1 Run `mise run check` on the lane head under one host ticket. Done when
      it exits 0 and this task names the head and the counts. Done on
      `ca27d3a4`: exit 0, 95.45% (22995/24090 statements), `dependencies:check`
      0, queued 2026-12-14T13:01:22Z and released 13:09:23Z. Re-run on
      `ea507fbe7` after the second review's answers: exit 0, the same counts,
      queued 14:05:51Z and released 14:11:38Z; and again on `ea2a0f10e` after
      the third review's answers: exit 0, 95.45% (22995/24090 statements),
      `dependencies:check` 0, queued 2026-12-14T15:05:03Z and released
      15:11:43Z.
- [x] 2.2 Read one independent review of the whole Change. Done when a receipt
      covers the range and its findings are answered. Done: three independent
      rounds reviewed `68a9b0caa..4d2bc0b00`; the third passed and required two
      text fixes, which `4d2bc0b00` makes. The receipt is `review-r3b.txt`.
