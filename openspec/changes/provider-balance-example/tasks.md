## 1. The example

- [x] 1.1 `internal/cli/provider/balance.go`: the `Example` reads `aigw provider balance`, `aigw provider balance
dmxapi`, `aigw provider balance dmxapi --json`; `grep -n 'ucloud' internal/cli/provider/balance.go` finds nothing.
- [x] 1.2 Run the built command's help and see the three lines: `go run ./cmd/aigw provider balance --help` prints
      `aigw provider balance dmxapi --json` and no `ucloud`.

## 2. The local gates

- [x] 2.1 `go test ./internal/cli/provider/... ./internal/cli/acceptance/...` passes.
- [x] 2.2 `mise run check` passes on the lane head.
