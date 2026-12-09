## 1. Pins

- [x] 1.1 Move Node to 26.15.0 and glab to 1.136.0 in `.config/mise/config.toml` and re-lock with `mise lock` for the three declared platforms. Done when `mise install --locked` installs both and `node --version` in the lane prints `v26.15.0`: `mise lock` checked six targets, each checksum equals the publisher's `SHASUMS256.txt` or `checksums.txt`, and the lane prints `v26.15.0` and `glab 1.136.0`.
- [x] 1.2 Move `golang.org/x/sys` to v0.51.0 with `go get` and `go mod tidy`. Done when `go mod tidy -diff` reports nothing and `go.mod` names v0.51.0.

## 2. Verification

- [x] 2.1 Run `mise run check` and `mise run dependencies:check` on the lane head. Done when both pass: check `sr1210a` of `0ab6c4ff` passed with statement coverage 95.44% over the 95.00% floor, and `dependencies:check` passed (2026-12-10 07:11).
