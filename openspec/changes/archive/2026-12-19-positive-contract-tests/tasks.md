# Tasks

## 1. Release source allowlist

- [x] 1.1 `internal/program/source.go` declares `ReleaseSourceVariables` with exactly the two GitHub variables and
      `UndeclaredReleaseSourceVariable`; `forgeSources` refuses an undeclared variable naming it to unset. Done: unit
      tests prove the allowlist equality, the name-shape matcher and the refusal.
- [x] 1.2 `tools/release/construction/build.go` `validateSources` uses the same matcher; the construction and
      release tests use the allowlist and one helper that clears the environment inputs. Done: the construction tests
      pass and no retired list remains in the repository.
- [x] 1.3 `README.md` and `docs/architecture/repository-tooling.md` state the declared variables and the refusal.

## 2. Closed flag and command surfaces

- [x] 2.1 `internal/cli/acceptance/preview_test.go` asserts the exact flag set of `self install` and
      `self uninstall` and refuses a synthetic undeclared flag before any read or write; `internal/cli/mutation_test.go`
      uses a synthetic undeclared flag. Done: the acceptance and CLI tests pass.
- [x] 2.2 `cmd/aigw/testdata/script/root.txtar` and `setup.txtar` drop the former-command and former-flag blocks.
      Done: the script tests pass and the closed tree is covered by `TestTheCommandTreeIsTheDesignedOne`.

## 3. Team manifest positive sets

- [x] 3.1 `internal/store/team_test.go` asserts the exact Grok family and route sets and the exact MiMo route set
      and drops the retired-route loops. Done: the store tests pass.

## 4. Specifications

- [x] 4.1 Delta specs modify the `command-line`, `client-programs`, `program-lifecycle` and
      `progressive-team-onboarding` requirements and add the `product-quality` positive-contract requirement. Done:
      `openspec validate positive-contract-tests --strict` passes and the merged result keeps every retained scenario.
