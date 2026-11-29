## 1. Ordered flush

- [x] 1.1 Flush the temporary file of a replacement in `internal/platform` with `F_BARRIERFSYNC` on darwin, falling back
      to `Sync` when the descriptor or its file system refuses the barrier and reporting any other failure, and with
      `Sync` on every other platform. Done when the package's tests pass on darwin, including the command issued, an
      interrupted barrier, each refusal, a failed flush, a pipe and a closed file, and `GOOS=linux go vet` passes.
- [x] 1.2 Say ordered rather than durable for the update's staging and the projection work in the change and release
      policy, and record the change under `[Unreleased]` in `CHANGELOG.md`. Done when the prose and Markdown gates pass.
