## 1. The example

- [x] 1.1 `internal/cli/provider/balance.go`: the `Example` reads `aigw provider balance`, `aigw provider balance
dmxapi`, `aigw provider balance dmxapi aihubmix --json`; `grep -n 'ucloud' internal/cli/provider/balance.go` finds
      nothing.
- [x] 1.2 Run the built command's help and see the three lines: `go run ./cmd/aigw provider balance --help` prints
      `aigw provider balance dmxapi aihubmix --json` and no `ucloud`.

## 2. The local gates

- [x] 2.1 `go test ./internal/cli/provider/... ./internal/cli/acceptance/...` passes.
- [x] 2.2 `mise run check` passes on `9965cc6d`, the head that named `dmxapi` alone.
- [x] 2.3 `go test ./internal/cli/ -run 'TestEveryLeafShowsOneToThreeExamples|TestPublicCommandHelpFitsDeclaredTerminalWidths'`
      and `go test ./internal/cli/provider/...` pass on the head that answers the review.

## 3. The independent review

- [x] 3.1 The example names `dmxapi` and `aihubmix`, and the design's reason holds for any reader: both probes read
      balance credentials, so neither is chosen by what one machine stores (finding 1, and finding 3's loss of a
      multi-provider example).
- [x] 3.2 The proposal and design cite the team file as what gives a provider a probe, name both causes of
      `no_probe`, call that report intended rather than misleading, and fix the two wording faults (findings 2, 4, 5).
