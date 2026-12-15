# Tasks: artifact values read from their source

## 1. The rule in the config

- [x] 1.1 Add the `operations.apply.guidance` item to `openspec/config.yaml`, stating that every value an artifact,
      a test, a configuration file or a report states is read from its owner — the file, the command's output or the
      record — in the step that writes it, names that owner, and that one self-read of every row against its source
      runs before a reviewer is invited. Done when
      `openspec instructions apply --change artifact-values-read-from-source` prints the rule verbatim.
      Evidence: that command printed the item at 2026-12-15T12:11Z, from the config block written in `76a88692d`.
- [x] 1.2 Run `mise run check` on the Change's head under one host ticket. Done when it exits 0 and coverage stays at
      or above the floor the coverage policy declares.
      Evidence: check `avrs1` on `255aca06`, rc0, 95.45% (22995/24090), ticket `check-avrs1` queued
      2026-12-15T12:16:33Z, released 12:22:27Z.
