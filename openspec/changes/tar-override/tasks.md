## 1. Override

- [x] 1.1 Override `tar` inside `@fission-ai/openspec`'s dependencies with 8.0.4 in `package.json` and relock. Done
      when the lock resolves `tar` 8.0.4 and changes no other package beyond removing the five dependencies of
      `tar` 7 that 8.0.4 does not have.
- [x] 1.2 Show that OpenSpec still loads with it. Done when OpenSpec's strict validation passes in the lane and the
      `tar` that `skills` resolves there is 8.0.4 with `x` a function.
