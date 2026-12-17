---
subject: aigw:decision:0015
role: decision
state: canonical
decision_id: DR-0015
decision_status: accepted
relations:
  canonical_for: Remove Versioned Credential Readers After Withdrawal
  amends: DR-0011
---

# DR-0015: Remove Versioned Credential Readers After Withdrawal

- Date: 2026-12-17
- Owner: AIGW maintainers
- Amends: [DR-0011](dr-0011-single-portable-token-backend.md) (credential command continuity)

## Context

Each release installed its own SHA-256-addressed copy of the credential
command under the platform data directory. Nothing removed an older copy.
[DR-0011](dr-0011-single-portable-token-backend.md) retained every versioned
reader and receipt byte-for-byte on withdrawal, because a content-addressed
path may serve another installation or a cached caller, and uninstall alone
could not prove that no such caller remained.

That rule left one full copy per release behind after the last client was
disabled or the program was uninstalled. Uninstall reported only that the
readers were kept, naming neither their folder nor their size. A user who
uninstalled had no supported way to remove them.

## Decision

AIGW removes the versioned credential reader pairs that it owns once no client
is enabled:

- After a successful synchronization or withdrawal whose configuration leaves
  no client enabled, and after an unconfigured uninstall withdraws every
  client, AIGW scans the `credential` namespace under its platform data
  directory.
- Only a reader pair that AIGW owns is removed: in an owner-private namespace
  folder, a real digest folder named by the reader's lower-case SHA-256 digest
  holding exactly the reader and its receipt, each a regular file owned by the
  user with link count one and the recorded mode (0700 for the reader, 0600
  for the receipt), whose bytes match the digest and whose receipt names it.
  The digest folder is removed once empty, and the namespace folder when it is
  empty too.
- Any other entry (a foreign file or folder, an incomplete pair whose receipt
  is absent or does not match, or a pair whose modes changed) is kept and
  reported by path. A pair whose removal fails is also kept and reported, and
  the failure does not undo the withdrawal that already committed.
- Uninstall reports the folder, each reader pair removed with its bytes, and
  every entry kept, in its text and in its JSON document. A disabled client
  that still calls a removed reader fails closed: the path is gone and the
  withdrawn configuration no longer names a working credential.

The uninstall target rule that accompanied this change is separate: uninstall
removes only the program running it, admits a symbolic or hard link to that
program and removes only the link, and `program.RollbackPath` refuses a path
without a folder instead of placing the rollback copy in the working directory.

## Alternatives Rejected

- **Retain every reader until the operator removes it** (the position of
  DR-0011): rejected because a disabled client's readers have no supported
  consumer, and the files and their sizes stay invisible to the operator.
- **Remove every digest folder under the namespace by prefix or age:**
  rejected because a pattern match cannot distinguish AIGW's pair from a
  foreign entry and would remove a reader that another installation wrote.
- **Prune only the previous digest after `aigw self update`:** rejected because
  it keeps one copy per release for every client still enabled, and leaves
  the older readers after the last client is disabled.
- **Treat a failed reader removal as a failed withdrawal:** rejected because
  the withdrawal has already committed and the kept entry is reported with its
  path and the fix; undoing a successful withdrawal for a cleanup failure
  would reintroduce the state the operator asked to leave.
- **Refuse `--path` for links to the running program:** rejected because
  operators install and invoke the program through links; the link is the
  named entry and removing only it leaves the program it names in place.

## Consequences and Boundary

Removing a reader after the last client is disabled relies on the enabled
client list in configuration, not on observing clients. A cached process that
still invokes a removed reader after its client was disabled loses the call and
fails closed; the current configuration no longer projects that reader anyway.

A reader that another AIGW installation still uses cannot be distinguished
from an unreferenced AIGW pair by content alone. It is removed along with the
local pairs when the local configuration enables no client: its path is
AIGW's owner-private data folder for this host, shared by installations of the
same release. The installed program that another installation still runs keeps
its own copy; the shared data folder's reader is an entry the other
installation reinstalls on its next synchronization, with the same bytes and
path.

Reader removal runs after the withdrawal has committed, so an error there is
reported beside the successful withdrawal rather than rolling it back. The
uninstall still removes the program and reports the kept entries and their
bytes.

## Evidence and Revisit

Tests in `internal/secret`, `internal/app/synchronization` and
`internal/cli/self` cover owned pairs removed, foreign and incomplete entries
kept, a reader whose removal fails, the unconfigured withdrawal removing
readers, and the uninstall output naming the folder, bytes and kept entries.

Revisit this record if a supported setup needs a reader to outlive the last
enabled client, such as an external integration that names a versioned reader
path directly, or if reader paths become shared across hosts.
