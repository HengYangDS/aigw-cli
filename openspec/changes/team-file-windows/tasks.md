## 1. The declared windows

- [x] 1.1 Name each of the seven families' windows and sources in `manifests/curation.toml`, and refuse in
      `tools/team` a window at or above the default, a window without a source, and a source without a window.
- [x] 1.2 Emit `context_window` from the declaration in `tools/team build`, with a test that the built file declares
      each declared window and that each refusal holds.
- [x] 1.3 Rebuild `manifests/team.toml`; `tools/team build --check` passes and the file declares the nine windows.
- [x] 1.4 State in `[0.18.0]` that the generated team file keeps the declared context windows.
