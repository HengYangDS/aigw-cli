## 1. Measurement

- [ ] 1.1 Record the clean-install census with each entry's parent and whether its range admits the move (design.md, Context).

## 2. Pins

- [ ] 2.1 Move the `tar` override from 8.1.2 to 8.1.5 and re-resolve; the diff touches only the expected entries.
- [ ] 2.2 Confirm the 18 admitted entries moved and that no entry beyond its parent's range changed.

## 3. Verification

- [ ] 3.1 `mise run check` passes on the clean head.
- [ ] 3.2 `mise run native` passes on the clean head.
- [ ] 3.3 `osv-scanner` reports no advisory over either lockfile.
