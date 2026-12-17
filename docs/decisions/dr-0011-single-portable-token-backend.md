---
subject: aigw:decision:0011
role: decision
state: canonical
decision_id: DR-0011
decision_status: accepted
relations:
  canonical_for: Select One Portable Token Backend
---

# DR-0011: Select One Portable Token Backend

- Date: 2026-08-23
- Last amended: 2026-12-17
- Amended by: the OpenSpec Change `drop-windows-and-intel-macos` on 2026-11-25; AIGW no longer supports Windows, so this record's Windows statements stay as written and no longer govern
- Amended by: [DR-0015](dr-0015-remove-versioned-credential-readers.md) on 2026-12-17; versioned readers are removed once no client is enabled, so the retention statements below no longer govern

## Context

AIGW originally assumed that a native credential service was usable on every
supported host. Headless Linux and constrained macOS sessions can lack that
service even though the filesystem provides a sound local security boundary.
Searching both a keyring and a file store would make Token authority ambiguous.

## Decision

Each installation selects one Account Token backend. Automatic resolution
honors an existing choice; only an unrecorded choice probes native-service
metadata and selects a fallback if that probe fails. The probe neither reads
Tokens nor proves future read/write permission or freedom from interaction.
The fallback is owner-only files on macOS and Linux, or current-user
DPAPI-protected files on Windows. The automatic choice is persisted
before the first credential mutation changes Token state. Read-only commands and
credential reads may use the resolved backend for that invocation but do not
persist a previously unrecorded choice. Explicit `keyring`, `file`, and read-only
`env` selections never fall through to another backend.

The Unix file backend accepts only current-user-owned directories and regular
files, requires modes `0700` and `0600`, rejects symbolic and multiply linked
files, and commits replacements atomically within the owning directory. The
Windows file backend binds encryption to the current Windows user through DPAPI
and uses bounded directory handles and same-directory replacement. Neither
implementation reads or migrates another product's credential state.

## Alternatives Rejected

- **Searching both a keyring and a file store:** rejected because Token
  authority would be ambiguous.
- **Independent host-local credential helper:** rejected and rolled back,
  because it adds another reader and caller boundary.
- **Silent backend migration:** rejected because it changes credential
  authority without the operator's decision.
- **Package-manager path for credential commands:** rejected because the
  installer owns its public link and may withdraw it before the successor is
  installed. AIGW cannot promise that cached callers retain that path.
- **Fixed private copy:** rejected for upgrades. It preserves old bytes, but
  replacement changes the pathname's identity. Go does not promise atomic
  `os.Rename` on Windows; open-handle sharing may also reject replacement.
- **Taking over items of the predecessor's reader:** adopted on 2026-10-13 and
  retired on 2026-11-15. The installed program migrated an item that trusted
  only `/usr/bin/security` once to its own ownership and converted it back
  before a rollback. It needed a second reader, a role per executable, a lock
  and a staging item, and it served only releases up to 0.3.5, which no
  supported transition reaches since 0.7.0.
- **Stable indirection:** rejected as a portable default. A Unix symlink can
  switch targets, but unprivileged Windows symlink creation requires Developer
  Mode. A forwarding executable adds another launcher contract.

## Consequences and Boundary

The private AIGW worker preserves go-keyring `v0.2.8`'s service, logical
Account slots and storage envelope. On macOS, the same AIGW executable now owns native
read, write and delete through Security.framework. An isolated denied
legacy-Keychain fixture showed that `LAContext` plus the per-query UI-fail
flag still invoked SecurityAgent. Its short-lived, single-operation worker
therefore disallows optional Keychain UI for each value operation, then
restores the process setting. macOS release binaries require cgo on both CPU
targets.

Writes carry the logical Token through standard input, never argv or the
environment; the native writer applies the same base64 envelope exactly once.
Native metadata observation requests attributes only, under the same no-UI
policy, without asking for password data.

An item created by the old `/usr/bin/security` writer denies the AIGW identity
the read. AIGW does not replace an item that it cannot read: macOS would accept
the new value and still refuse the read (measured on 2026-11-15). The worker
runs no other program, changes no access list, prompts for nothing and selects
no other backend. Such an item is no Token that AIGW can use. A command that
needs the credential for its own purpose ends there, says that another program
stored the item and names the fix: have the credential at hand, delete the
item with that tool and store the credential again. A command that reconciles
several clients leaves the client of that provider waiting with the same fix,
as it does for a missing or an empty Token, and completes for the others. The
readiness of a Token is decided once, before a credential reader is installed,
from the worker's observation of presence and emptiness; the check of the
installed reader stays the reader's own and names no item. AIGW does not
replace the item itself, although macOS would let it delete one: a write that
failed after the deletion would lose a Token that the other program may still
use. Every AIGW executable takes the same path, so a worker needs no knowledge
of its installation.

A release from 0.4.1 to 0.7.2 took such an item over only when its installed
program read or replaced it. Balance credentials and Tokens that no command
read, items that only a versioned credential reader or a portable copy without
a retained predecessor used, and items left unused after a 0.7.x Homebrew
rollback stayed the old writer's.

Native Keychain failures retain a typed numeric OSStatus through the bounded
worker's stderr and the credential command's safe evidence. A refused read or
write has one status, -25293, for a locked keychain and for another program's
item, so the worker adds whether the keychain that holds the item was unlocked,
both before the operation and after its refusal. Standard output
remains Token-only on success and empty on failure. The worker sends no item
name, path, raw backend text or secret data; its parent rejects extra diagnostic
fields. This exposes the actual native failure without guessing that the store
is locked, retrying a denied read or changing authorization.

The successor uses the predecessor's exact physical Account name, including
`diagnostic@<account>` for the separate optional provider-diagnostic credential.
Changing the reader implementation must not change storage identity or require
Token enrollment again. An item that AIGW creates names the AIGW signing
identifier and team in its access list rather than one executable's bytes, so
later signed releases read it as it is, while ad-hoc builds are denied. The
worker creates an item with its label in one call, so macOS names the item by
that label when it asks for access. A write or a delete acts on the item that
its lookup found, and looks the slot up again, with at most five lookups, when
another process changed the slot meanwhile.

A program rollback moves no item. A release from 0.7.0 on reads AIGW-owned
items as they are, and no older release reads the configuration, so neither a
portable rollback nor a Homebrew downgrade has an item to convert.

Earlier unreleased candidates created
`native@` shadow items.
Preserve an exact item until its retained consumer and rollback owner release
it; then retire it through its existing owner, never by prefix-based deletion.

The independent host-local helper cutover was rejected and rolled back. It is
not the product's credential reader or Token backend. This decision does not
forbid an AIGW-owned copy of the same executable to keep the existing
credential command reachable during package-manager replacement; that
delivery path remains subject to
[installed-transition acceptance](../governance/change-and-release-policy.md#native-platform-evidence).

A successor must execute every retained original credential command before
client projection refresh, then prove update, rollback and re-upgrade against
the same item. Source-only worker tests do not admit deployment.

**Release identity and credential authorization.** Release construction owns
distribution signing; the credential store owns authorization to each retained
item. Signing-key custody, recovery and rotation are not an AIGW Account or
Token backend. No private signing material belongs in the repository or client
configuration. Installing or using published AIGW requires neither developer
membership nor the publisher's private key. An individual may also be the
publisher; that is a separate role, not a prerequisite imposed on every
workstation user.

Distribution and credential authorization retain separate acceptance
boundaries:

| Boundary                     | Required outcome                                                                                                              |
| ---------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| Reproducible construction    | Verify deterministic archives, checksums, provenance, and ad-hoc native signatures where required.                            |
| Public macOS distribution    | Verify Developer ID signing and accepted Apple notarization before publishing final bytes.                                    |
| Routine credential access    | Use the selected backend and exact slots without fallback or access-control modification; no command changes an item's owner. |
| Installed release transition | Prove retained-item access through update, rollback, and re-upgrade using original client commands.                           |

The release owner applies the signature required by the selected distribution
mode before final inventory and checksums. Reproducible construction, publisher
trust, notarization, and retained-item authorization remain distinct claims. The
[release policy](../governance/change-and-release-policy.md#reproducible-assets)
owns their executable acceptance and current channel requirements.

Following [Apple's subsystem-specific trust model](https://developer.apple.com/library/archive/technotes/tn2206/_index.html),
credential authorization, distribution trust and notarization remain separate
acceptance decisions. A successful signing check does not substitute for the
retained-item journey, and a retained-item journey does not establish public
distribution trust.

Pre-archive acceptance uses isolated synthetic native items or explicit
environment credentials. An untagged Developer ID candidate may prove stable
designated requirements across signed versions; an ad-hoc cdhash is a different
identity. Neither identity equality nor signing migrates a legacy physical item.
After archive and final signing, the exact copied production reader must prove
authorized access to each selected operator Account and diagnostic slot before
any host projection or package link changes. Retain original commands and items;
denial blocks that cutover, not unrelated source or platform acceptance.

**Product reader and migration boundary.** The product reader is AIGW's
existing credential command and one selected backend. On macOS, its bounded
credential subprocess uses the existing logical Account grammar and envelope
with noninteractive Security.framework operations at its own physical Keychain
slot. The proposed user-private executable copy changes the command's installed
location without adding a reader or Token backend; preservation of native item
authorization still requires the retained-item journey. No independent helper
reader, host script, service, or second Token backend is admitted.

| Path                                          | Disposition                      | Reason                                                                                         |
| --------------------------------------------- | -------------------------------- | ---------------------------------------------------------------------------------------------- |
| Bounded AIGW credential worker                | Selected                         | Keeps one command, item grammar and backend; native macOS reads fail without authorization UI. |
| Independent host-local credential helper      | Rejected                         | Adds another reader and caller boundary.                                                       |
| Content-addressed AIGW executable copies      | Selected design; cutover pending | Keeps each projected command's executable bytes available across package replacement.          |
| Security.framework same-executable operations | Selected for macOS               | Keeps new writes readable by AIGW and suppresses legacy-item prompts.                          |
| One-time retained-item migration              | Retired on 2026-11-15            | Served only releases up to 0.3.5; an item of another program is refused with its fix.          |
| Silent backend migration                      | Rejected                         | Changes credential authority without the operator's decision.                                  |

The existing optional `credential_command` configuration is an explicit
external-integration contract, not permission to install an independent helper
or automatic Keychain recovery path. Its presence does not establish an
approved deployment consumer. Product defaults continue to use AIGW itself.

**Credential command continuity.** Releases up to 0.3.5 project the CLI
executable itself; an unreleased early form of this Change created one
fixed-path AIGW copy. The current Change derives a SHA-256-addressed path from
executable bytes, but that source behavior is not yet an installed-product
guarantee. Installed clients of 0.3.5 and earlier still invoke Homebrew's
public binary link, whose lifetime is owned by Homebrew, not AIGW.

Direct immutable versioned AIGW paths are selected for implementation. Prepare
and verify successor bytes before projection. Old commands keep their old
bytes; rollback reselects them without replacing an in-use file. Native
acceptance remains mandatory.

The selected path is another installation of the same AIGW credential
reader, not an independent helper or Token store. It lives in an owner-only
AIGW data namespace resolved on the destination host. Preparation is
create-if-absent and byte-verified; projection switches only after the new
command passes its selected backend. Old copies are not removed merely because
the current configuration points elsewhere: explicit, cached, rollback and
unknown consumers must be accounted for before exact deletion.

Windows file creation and shell execution have different path limits. A deep
canonical reader can exist while `cmd.exe` cannot invoke it. Shell projection
uses only an OS-provided short ancestor name, checked against the same native
file identity. Parsing preserves that exact command spelling; the retained
reader owner checks native namespace identity without expanding paths. It neither
creates aliases nor changes short-name policy. The chosen spelling must remain
stable through reader preparation; no usable native name means no projection
commit. An extended path prefix alone does not qualify a shell invocation.

Explicit portable uninstall withdraws managed projections and removes the
selected installation executable and its single rollback copy. It retains
every versioned reader and receipt byte-for-byte: the content-addressed path
may also serve another installation, and a cached caller may still invoke it.
Keeping the executable does not authorize a withdrawn Client Binding. Absent
readers are not created. Exact reader retirement requires separate
evidence that no cached, rollback, explicit, or other-installation consumer
remains; uninstall alone cannot establish that fact.

This choice does not retroactively protect cached commands of 0.3.5 and earlier
that name the Homebrew link. Reprojecting client files cannot prove that an
existing session reloads its command, and no release since 0.7.0 reads that
release's configuration. An upgrade from 0.3.5 or earlier is therefore a new
setup: a session that still calls the public link fails until its client is
set up again, and AIGW neither seizes Homebrew's link nor claims an
uninterrupted transition.

Later versioned-path upgrades must keep old commands callable
throughout. Native macOS Keychain, Linux backend and Windows credential tests,
including retained state and interruption, remain release gates.

The platform constraints above follow [Go's `os.Rename` contract](https://pkg.go.dev/os#Rename),
[Windows symbolic-link requirements](https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-createsymboliclinkw),
and [Windows file-sharing rules](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-createfile3).

Before a successor can replace a working installation, the existing release
journeys must establish all of these boundaries:

1. Identify exact predecessor and candidate artifacts, selected backend and
   retained item. Matching paths or service names alone do not prove access.
2. Capture each client's original executable, arguments and environment before
   replacement. Execute those snapshots before sync or client refresh after
   update, rollback and re-upgrade. Capturing a later command must not overwrite
   an earlier snapshot.
3. Before switching a client, prove captured predecessor and signed-successor
   access to the same selected Token and each configured diagnostic credential.
   Update, rollback and re-upgrade preserve that identity. A predecessor Token
   rotation after rollback must be immediately visible to the successor without
   restaging. Environment-backed fixtures and new-client runs do not qualify a
   Keychain transition or recovery of every existing session.
4. Verify bounded failure, interrupted replacement, exact rollback and uninstall
   preservation. Test the native no-UI policy separately; process timeout alone
   cannot suppress an operating-system prompt.

These are source and release acceptance requirements, not authorization to read
operator credentials, enroll items, alter ACLs, install software or restart
clients. The working predecessor remains installed until the exact transition
has evidence and the operator admits the cutover. A denied candidate blocks
that transition, not unrelated source, documentation or platform work.

One provider Token is sufficient on a supported workstation even when no
native credential service is available. Existing keyring Tokens remain in
their selected backend; there is no dual-read compatibility period. Operators
must make any intentional backend change explicitly.

## Evidence and Revisit

Revisit the native reader when an operating-system contract changes or exact
native evidence contradicts its security or lifecycle assumptions. A replacement
requires an explicit product decision, preserves one backend authority, and
removes the superseded implementation. This trigger does not reactivate the
rejected host-local helper.
