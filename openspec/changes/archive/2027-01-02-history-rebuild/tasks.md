## 1. Prepare and rebuild

- [x] 1.1 Bind the ETHOS runtime that ships the history rebuild commands. Met
      2026-12-26: Change `rebind-ethos-0-3-0-beta-1` landed at `ff236c242` and
      selected runtime `0.3.0-beta.1` (`afc4dcbf…`), whose
      `ethos lane repair-signature --rebuild` and `ethos publish --rebuild`
      carry readiness, apply, rollback and publication. The repository now
      pins `0.3.0-beta.2`, which carries the same commands.
- [x] 1.2 Land the rebuild record (`rebuild.toml`) naming the GitHub ref set and
      each ref's disposition, with the keyed transform entries, and have its
      rebuild readiness report no gap. It closes when the record is on `dev`
      and `ethos lane repair-signature --rebuild … --key-stdin` reports
      `ready_to_rebuild` with no required gap. Met 2026-12-28: the record with
      base `ee2301559` landed at `0cf0582bd` on `dev`, and the real-root
      readiness at 20:25 CST reported `ready_to_rebuild` with no required gap
      (runtime 0.3.0-beta.2; evidence
      `build/evidence/history-rebuild-20261226/readiness-real-3.json`).
- [x] 1.3 Rewrite the history once through
      `ethos lane repair-signature --rebuild … --apply`, re-create the GitHub
      project, publish the rebuilt branches and retagged releases with CI off
      until every tag is published, then restore the Releases and the project
      settings. It closes when GitHub holds the rebuilt refs and the restore
      checks pass. (Met 2027-01-02: the rebuilt history was published from
      record `history-rebuild-2` — the corrected successor of this record — into
      the re-created project, 53 tags and `dev`/`main` at `3fff17927`, the
      settings and protection restored, 52 Releases restored, Actions enabled,
      and `restore_github.py verify` reported `verify: ok`, 55 remote refs
      matching local. The 11 Releases of retired tags were not restored.)
- [x] 1.4 Retire every tag outside the record's retag set. It closes when
      GitHub holds the retag set and no other tag. (Met 2027-01-02: GitHub holds
      the record's 53 retag tags and no other tag; `verify` reported 55 refs,
      53 tags plus `dev` and `main`.)
