## 1. Measurement

- [x] 1.1 Record the clean-install census with each entry's parent and whether its range admits the move (design.md, Context): 35 out of date, 18 admitted, 32 beyond a parent's range, at 09:00:08.

## 2. Pins

- [x] 2.1 Move the `tar` override from 8.1.2 to 8.1.5 and re-resolve; the diff is 18 version lines plus the override, and `npm update` reported 0 vulnerabilities.
- [x] 2.2 Confirm the 18 admitted entries moved and that no entry beyond its parent's range changed: `npm outdated --all` after the resolution lists 32 entries, and only `@types/node` is an optional entry that is not installed.

## 3. Verification

- [x] 3.1 `mise run check` passed on `da01ee9bb`: `check=0`, statement coverage 95.44% over the 95.00% floor, `dependencies:check=0` (ticket `check-1209t091019`).
- [x] 3.2 `mise run native` passed on `da01ee9bb`: no failure, statement coverage 95.44%.
- [x] 3.3 `osv-scanner` over `go.mod` and `package-lock.json`: 111 npm packages, no issue (09:18:45).
