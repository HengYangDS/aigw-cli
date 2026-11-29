## 1. Commands that split the quality graph

- [x] 1.1 Add `tools/ci quality --except <gate>` and `tools/ci gate <gate>`. Done when tests show that `--except`
      runs the quality commands without the named gates, `gate` runs exactly one gate's command, and both refuse an
      undeclared name, and `--except` a gate that `quality` does not run, before any command runs.

## 2. The proof's gates

- [x] 2.1 Run the selection tests in a test gate of their own, with locks that let it run beside `go-behavior`, and
      the static gate without them. Done when the profile's test requires every quality gate to run in exactly one
      proof gate and the new gate's bound to outlast its command's, and both pass.
