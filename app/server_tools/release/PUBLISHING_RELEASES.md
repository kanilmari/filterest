<!-- PUBLISHING_RELEASES.md -->
<!-- Defines chat-authorized publication and optional owner terminal signing. -->
<!-- Connects reviewed source/payload contracts with exact remote readback. -->
<!-- Preserves existing release history and keeps signing custody with the owner. -->
# Publishing a verified standalone release

The public publication command publishes a new Filterest version to
the repository named by `app/server_tools/repo_details.json` from the repository's clean `main` branch. It needs the
maintainer's existing Git and GitHub CLI authentication; it never reads private
installation credentials or requires another source repository.

The account's GitHub Actions audit reads every repository page with
`gh api --paginate --slurp`. A GitHub CLI without `--slurp` stops already at the
plan with `unknown flag: --slurp`. Ubuntu 24.04's packaged 2.45.0 is such a
version; 2.100.0 from GitHub's own release page works. Check `gh --version`
before the plan.

Use the source sequence described by [candidate preparation](PREPARING_RELEASES.md)
and [candidate promotion](PROMOTING_RELEASES.md): reviewed source **S**, candidate
metadata commit **C**, then published identity commit **P**. Promotion changes
only the release ledger and build identity between C and P. Rebuild the final
assets from P before publication, because candidate binaries embed C.

## Repository identity and a future owner change

`app/server_tools/repo_details.json` is the only active source of the GitHub
`host`, `owner` and `repo`. The current values are not changed by centralising
them. For the planned source change, first confirm the destination repository
exists and its first history-free snapshot has been published. Change the owner
in this file in a separately authorised release. An existing checkout cannot
fast-forward to an unrelated snapshot root by changing its origin. Those
installations need a separately planned transition.

Go embeds this file into each binary. Editing a deployment file cannot redirect
that binary's update check. Python publication tools read the same JSON; the
installer and updater call its standard-library Python address helper. Python 3
is already a native installation dependency. No jq or network configuration
lookup is added. Missing, ambiguous or malformed metadata is an error, with no
fallback to an earlier account.

Native setup validates this file before profile selection, package retrieval,
server shutdown or binary selection, including development, dependency-only,
already-current and local-binary installs. Python publication and policy modules
do not read it during import; each command loads it inside its error handler.
A missing, unreadable or invalid file stops these commands with one diagnostic
and a nonzero status, without a traceback or installation paths:

```text
Invalid or unavailable repository identity; check app/server_tools/repo_details.json.
```

The shell scripts already require `server_tools/lib` and a source installation;
they are not standalone curl-to-shell installers. Distribute them with the
matching source tree, `repository_details.py` and `repo_details.json` (as the
source release archive does). Do not copy just one script to another version or
inline another handwritten owner. For tooling, from the repository root:

```sh
python3 app/server_tools/lib/repository_details.py web
python3 app/server_tools/lib/repository_details.py git
python3 app/server_tools/lib/repository_details.py release-api
python3 app/server_tools/lib/repository_details.py download vX.Y.Z
```

The optional `FILTEREST_RELEASE_REPOSITORY` compatibility setting may only equal
the declared repository; it cannot choose a different update source. The updater
also refuses a missing, multiple or mismatched effective origin before retrieving
release evidence. Review and update clone remotes as part of an actual move.
The publisher still verifies both fetch and push remotes, account authority,
Actions policy, exact commits and asset readback.
An account rename and a transfer to a different account are separate operations:
centralising addresses does not grant the new account publication authority or
move unrelated repositories. The existing approved Actions exception must still
be verifiable; if the new account does not own it, publication stops until that
policy is separately reviewed.

Rollout is separate from moving the GitHub account: first ship this mechanism,
then coordinate the approved destination, the release carrying its identity and
each installed site's update with the owner. A binary already installed still
uses its embedded address. Centralisation alone does not update old binaries,
remotes, authentication or private maintenance tools. The maintenance shell must
consume the same identity in its own integration batch; it is not changed here.
Never rely on the previous account name remaining available or on its redirects.

## Review and owner approval in chat

The ordinary flow is **build → worker reviews → the owner's "ok" in chat →
publication → site rehearsals with the owner's approval**. Worker review and
the applicable release gates must approve the exact P commit and final bytes
before asking for publication approval. K343 (11 October 2026) removes mandatory
owner terminal signing from publication; it does not waive any release gate.
Final publication still requires the complete
[unsigned bundle contract](BUILDING_LINUX_ASSETS.md#final-unsigned-source-and-oci-bundle),
including source and any managed OCI images. Checksums, source chronology,
clean main and exact remote readback remain mandatory.

For unsigned publication, the agent transcribes the owner's actual chat approval
into a separate JSON file outside the bundle (for example, ignored
`data/release/9.4.0/owner-approval.json`). Use exactly these fields:

```json
{
  "schema_version": 1,
  "approval_type": "owner_chat_approval",
  "owner": "<owner from repo_details.json>",
  "approved_at": "<actual UTC YYYY-MM-DDTHH:MM:SSZ>",
  "wording": "<owner's exact approval wording>",
  "published_commit": "<full reviewed P commit>",
  "manifest_sha256": "<SHA-256 of exact release_manifest.v1.json bytes>"
}
```

Copy the chat timestamp and wording, preserving the original language. Bind them
to the reviewed P and canonical manifest digest; never invent approval or reuse
approval for different bytes. Approval must follow the published identity's
creation and cannot be in the future. Missing, malformed, empty, mismatched or
symlinked records refuse before remote reads. The command checks the record again
before pushing and publishing. It records `signing_status: "unsigned"` and the
complete `owner_approval` object in its plan and publication receipt. This is an
agent-recorded authorization, not a signature or installation trust evidence.
Retain the worker review/gate evidence with the approval and final readback receipt.
Do not edit the immutable source ledger to insert a later chat approval.

### Explicit conditional authorization recorded before the final build

The seven-field `--owner-approval` mode above is unchanged: its real chat
approval timestamp must follow the published identity. Do not substitute the
agent's later recording time for that timestamp, or backdate the identity.
When the owner explicitly authorizes publication after tests and review before
the final bytes exist, a separate `--owner-advance-approval FILE` mode can record
that conditional authorization honestly. This is an explicit mode choice, not
an automatic fallback after ordinary approval fails. Select only one mode.

The advance record has exactly the following shape. Values below are explanatory
placeholders, not approval evidence:

```json
{
  "schema_version": 1,
  "approval_type": "owner_chat_advance_approval",
  "owner": "<owner from repo_details.json>",
  "authorization": {
    "chat_date": "<known owner-local YYYY-MM-DD>",
    "chat_timezone": "<known IANA timezone, e.g. Europe/Helsinki>",
    "recorded_at": "<actual UTC time the agent recorded the transcript>",
    "wording": "<owner's exact conditional publication authorization>",
    "target_version": "<single declared version, matching --expect-version>"
  },
  "binding": {
    "published_commit": "<full reviewed P commit>",
    "manifest_sha256": "<SHA-256 of exact release_manifest.v1.json bytes>",
    "bound_at": "<actual UTC time this final-byte binding was recorded>",
    "review_completed_at": "<actual observed UTC completion time of the final review>",
    "review_file": "<plain filename of the reviewer output next to this record>",
    "review_sha256": "<SHA-256 of those exact reviewer-output bytes>"
  }
}
```

The known chat date and timezone describe the human message; `recorded_at`
describes the agent's transcription, not the chat event. If the chat's precise
timestamp is unavailable, do not invent one. The target version is the agent's
declared scope for this one publication, not a claim that the owner typed its
number. The agent must verify that the wording actually authorizes that scope
after its conditions; a general permission unrelated to this task is insufficient.

Build final P and its bundle, complete the applicable tests and independent
review, then create the final binding. Its review file must contain exactly one
`VERDICT: PASS` line (optional Markdown bold is accepted), a line beginning with
the plain or bold `Not verified:` marker (limitations may follow on that line),
and exactly this plain target line, filled with the reviewed tuple:

```text
PUBLICATION_TARGET: <version> <full P commit> <manifest SHA-256>
```

The published identity must precede the observed review completion; that
completion must follow transcript recording and precede the binding. All UTC
fields use `YYYY-MM-DDTHH:MM:SSZ` and none may be in the future. The known chat
date cannot follow the local day of transcript recording. Evidence is a bounded,
regular UTF-8 file next to the operator record; links and path traversal refuse.
The complete record, review hash and exact target are checked again before the
push and before making the draft public. Changed evidence, another target tuple,
missing review, ambiguous verdicts or signed-path selection refuse; they never
downgrade verification. Final source/binary/bundle checks, account policy, remote
history and every asset readback remain unchanged.

Other verdict occurrences, including bulleted, quoted or differently cased
verdicts, make the report ambiguous. Keep the raw final report from the other
model family's independent CLI review; do not edit a target line or remove an
unwanted verdict. Retain the review's task/run reference alongside the receipt.
The publisher checks the supplied bytes and markers, not how the file was
produced; independent, unedited review provenance remains an agent/process duty.

The receipt retains the distinct advance record under `owner_approval` so a
reviewer can distinguish owner provenance from the later agent binding. Neither
mode authenticates chat authorship cryptographically, proves a timestamp's
truth, or replaces review of the authorization's actual meaning. Tuple/hash
checks protect the final binding to its declared version/commit/bundle and
review-file bytes. They do not prove that copied authorization wording covers
a different declared version or scope. Determining the actual authorization's
meaning and scope remains the agent's/process responsibility; a materially
different scope requires its own authorization. There is no one-use
authorization registry or automatic authorization age limit. Repeat publication
of the same target is blocked by the existing remote tag/release checks.

Release **9.4.0**, database **9.11.0** (K337), follows this unsigned path after the
owner's main freeze on **14 October 2026** (K338). Like 9.3.23, deploy it site by
site over SSH, with the owner's approval for each target and its rehearsal,
backup and recovery checks. Publication approval does not authorize site changes.
The 9.3.23 ledger's candidate and published build identities describe source
chronology; its checksums and readback receipt establish publication, without
owner signatures. Preserve that history as recorded.

## Optional owner signing and independently provisioned trust

Signing remains available for future releases and required for signed managed
updates. For the signed path, the owner runs the existing
`release_signing` command directly in their own terminal, outside agent tools and
session recordings. K294 custody is a passphrase-protected encrypted container
on the owner's control workstation, outside repositories, with separately
protected offline recovery copies. Use an owner-only directory (0700) and
containers (0600). Public Filterest and private Easelect use independent keys.
The encrypted format remains unchanged; removable media is an optional recovery
location, not mandatory live custody.

The key-path setting `FILTEREST_RELEASE_SIGNING_KEY_FILE` (or the separate
`EASELECT_RELEASE_SIGNING_KEY_FILE`) selects a container, never a passphrase.
The owner builds the signer locally from reviewed source, then runs `keygen`
with `--product filterest --public-key-file /protected/public-key.txt` for initial
setup, and `fingerprint --product filterest` to authenticate the unlocked public
identity. Passphrases are entered only through the non-echoing controlling
terminal; flags, environment, stdin, files and agent messages cannot supply them.
No controlling terminal means refusal. Agents/build tools never handle live keys.

The owner signs the exact canonical UTF-8 manifest with final LF using:

```bash
/outside/reviewed-release-signing sign --product filterest \
  --input-file /outside/final-assets/release_manifest.v1.json \
  --output-file /outside/final-assets/release_signatures.v1.json
```

The signer validates composition/canonical bytes before unlocking and never
overwrites an output. Signing is domain-separated Ed25519 over the exact bytes,
including LF. One-image packet output has twenty files. Do not edit the
manifest or payloads after signing. Only the signed artifacts and public trust
policy are needed for subsequent verification/publication. Supplied signatures
retain the existing authentication path and owner authorization by signature;
the unsigned chat-approval alternative cannot bypass failed authentication.

Provision public trust through an independently authenticated operator channel,
outside both source and bundle directories. Verify the full SHA-256 fingerprint
of the raw Ed25519 public key, composition, publisher, validity window and revoked
status. Actual owner fingerprints are recorded during owner setup, not invented
in source. The policy file must be regular, operator/root-owned, not writable by
group/others, and use no symlink path. Preserve the independent revision floor
outside release and database-restoration state. Bundled policies and public
test-only fixture keys cannot establish trust. See [SECURITY.md](../../../SECURITY.md#release-signing-and-trust)
for rotation, revocation and recovery.

### Signing a coexistence contract

When the [reviewed bundle](BUILDING_LINUX_ASSETS.md#signed-coexistence-contract-metadata)
requires `rolling_contract_v1`, the owner also signs its completed coexistence
contract in their own terminal:

```bash
/outside/reviewed-release-signing sign-rolling --product filterest \
  --input-file /outside/final-assets/rolling_contract.v1.json \
  --manifest-file /outside/final-assets/release_manifest.v1.json \
  --output-file /outside/final-assets/rolling_signatures.v1.json
```

The existing encrypted key and non-echoing terminal reader are reused. The
signer validates canonical bytes, composition and the exact target-manifest
binding before asking for a passphrase. `--manifest-file` is required only for
this operation. Output remains exclusive; rotation appends only signatures
from this same `filterest-rolling-contract/v1` domain. Manifest, trust-policy
and rolling-contract signatures cannot substitute for one another.

Both release and rolling envelopes must pass the independent composition
policy, current validity/revocation checks and the independently retained
revision floor. The contract binds complete old/new identities; an old bridge
binary can verify a later target manifest naming itself as the old participant.
Bundle keys and a contract's claimed revision are never local trust inputs.
Publication still authenticates exact files; owner chat approval cannot turn
a partially signed rolling bundle into an unsigned fallback.

The Go bridge's `rolling-info` describes parser support and explicitly reports
`rolling_serving_supported: false`. Positive authentication or observed
`rolling_contract_v1` support is not evidence that serving roles, a single
writer generation, preparation, or a two-slot traffic switch are implemented.
Do not enroll that capability on a host merely because a bundle requests it.
See the [runtime contract](../../docs/instructions_and_documentation/runtime_contract.md#signed-coexistence-checks)
for the current early refusal and explicit configuration.

## Installation-host verification and executor contract

`./filterest verify-update` continues to refuse unsigned managed OCI updates.
Chat authorization for publication cannot authenticate an installation update.
One-click signed updates need owner signing and independently provisioned trust
to be set up first, plus the executor's existing site approval and recovery gates.
Unsigned 9.4.0 uses the site-by-site SSH procedure above, as 9.3.23 did.

The public `./filterest verify-update` command checks signed managed OCI updates
offline, from trusted installed tools. It emits exactly one JSON verdict (exit 0
for `accepted`, 1 for `refused`) with numbered check results and reasons. It reads
archives without extracting them, runs only the independently provisioned Go
authentication bridge, and performs no network, database, Docker, service or
installation mutations. A program inside the bundle is never a verifier.

Build the existing bridge once from reviewed trusted source, independently of any
incoming bundle, and provision it as an operator/root-owned executable that other
users cannot write:

```bash
go build -o /protected/filterest-manifest-verification ./server_tools/release/manifest_verification
```

This build runs from `app/`; installation verification itself needs Python's
standard library and the prebuilt bridge, without Go, Git or package downloads.
The bridge is mandatory for the command, Python library and execution-lock
recheck. Missing, unprotected or bundle/source-provided executables refuse;
verification never falls back to compilation. Release packaging tools retain
their separate local Go build behavior.
The Python implementation is under `server_tools/update_verification/`. It reuses
the S1.3 authentication/archive/OCI contracts, including the migration runner's
own transaction/error classification through the bridge's `inspect-migrations`
operation. Publisher authentication binds a complete source archive to its
reviewed commit; the host checks the signed archive digest, Git-archive commit
marker, embedded Filterest build/version/ledger identity and migration bytes.
The publisher's exact Git-tree comparison remains a publication responsibility.

Independently provision the trust policy, retained revision floor, selected
composition, accepted offer's manifest SHA-256 and installation baseline. Keep
the baseline, prior verdict and trust floor outside the database/restoration
scope. Trust, baseline, observations, prior verdicts, image identity and the
bridge must be outside source/bundle directories, regular, operator/root-owned,
not group/world-writable and reached without symlinks. The host evidence is an
operator assertion, not a new bundle-selected trust policy or automatic audit.

The version-1 baseline has exactly these fields:

- `schema_version: 1`, `baseline_type: "filterest_update_baseline"`,
  `installation_id`, `composition_id`, `approval_reference` (the external audit).
- `installed`: `app_version`, `database_version`, `composition_revision`.
- `ledger`: rows sorted by filename, each with `id` (exported `filename`),
  `applied_at` (consistently formatted timestamp or null), `content_sha256`,
  `outcome`, `provenance`. Preserve missing evidence columns as null values.
- `ledger_sha256`: SHA-256 of the ledger's canonical sorted-key compact JSON,
  UTF-8, final LF (`canonical_json_line`); include timestamps and nulls.
- `legacy_exceptions`: a filename-to-review-reason object naming exactly every
  all-null evidence row and `optional_failure_skipped` row. Bootstrap evidence
  stays `bootstrap_baseline`/`bootstrap`; it does not claim SQL execution.
  Unresolved self-managed failures/interruptions always refuse, even if reviewed.
- `migration_prefixes`: independently approved component-to-source-directory
  paths; Filterest uses `app/server_tools/migrations`. The later Easelect adapter
  supplies its private component prefix and includes every component source.

The fresh observation has exactly `schema_version: 1`,
`observation_type: "filterest_update_observation"`, the same installation and
composition IDs, `installed`, `ledger`, plus:

- `observed_at`: UTC `YYYY-MM-DDTHH:MM:SSZ`, at most five minutes old.
- `capabilities`: the trusted executor's supported protocol capability names.
- `platform`: `os`, `architecture`, `cpu_features`, `postgresql_major`,
  `extensions` (name-to-version object), `docker_engine_version`,
  `docker_compose_version`. Normalize service versions to `major.minor.patch`.
  The verifier also checks the actual local OS/CPU architecture.
- `capacity_paths`: each signed allocation purpose mapped to an existing
  absolute directory on its actual filesystem; include Docker storage and all
  recovery scopes. `capacity_minimums`: each purpose mapped to positive `bytes`
  and `inodes`, conservatively measured by the trusted caller for this site.
  Cover database/roles, media, settings, projects and retained old release/image,
  including temporary restoration/rehearsal copies that coexist during execution.

Capacity uses the greater of each signed allocation, host minimum and inspected
payload footprint. Allocations sharing a device are added together, then one
fixed-byte reserve plus the signed percentage of total device capacity is kept.
Available bytes and inodes are sampled with `statvfs`; a separate purpose cannot
spend the same free space twice. Unknown mounts or missing evidence refuse.
The Docker inode floor includes the OCI wrapper and every entry in every layer,
including whiteouts, links and empty directories, with a parent-directory
allowance for each entry. Repeated paths/layers are counted again; overlay merges
and deduplication never reduce the required capacity.
The signed route must equal every archived, unapplied SQL filename in global
order; an executor must not suppress work with its migration allowlist.

```bash
./filterest verify-update --bundle /protected/staged-bundle \
  --authentication-bridge /protected/filterest-manifest-verification \
  --trust-policy /protected/release-trust.json --minimum-trust-policy-revision 1 \
  --composition filterest --expected-manifest-sha256 <accepted-offer-sha256> \
  --baseline /protected/installation-baseline.json \
  --observation /protected/fresh-installation-observation.json
```

**Easelect adapter, separate private implementation:** call the trusted public
launcher, persist its accepted verdict in the protected host journal, acquire
the existing site execution lock and retain it through mutation/handoff. Capture
current installed identity, complete ledger, platform/service facts and capacity
minimums under that lock, then call `recheck_under_execution_lock` with a fresh
`observe()` callback. The CLI equivalent adds `--recheck-verdict /protected/prior.json`
and `--image-identity /protected/loaded-image.json` while the caller holds its lock.
Recheck reauthenticates current trust and rereads the baseline, all payload bytes
and capacity. Its trust floor is the greater of the supplied floor and the prior
accepted policy revision; a lower revision refuses. The authentication report
(policy revision, signing fingerprints and signature-envelope digest) must also
match the prior verdict. Changed approved identities, ledger, bundle, trust/signature
evidence or image require a new preflight. The function contract does not acquire
or prove the caller's lock.

The image identity object contains exactly `manifest_digest`, `config_digest`,
`archive_sha256`, inspected independently by the adapter. Persist those pins,
load the pinned archive only, verify the loaded image's configuration digest
(Docker image ID), and use immutable digest references for rehearsal and run.
Call `require_verified_image` before rehearsal and activation; it refuses tags,
replacement digests and any rebuild (`rebuilt=True`). Rebuilding from verified
source cannot substitute for running the verified image. If source staging is
needed, the trusted `extract_verified_sources` library helper copies only pinned
regular archives into a new private directory; it never executes source and is
not invoked by the read-only command. Do not use a bundle-provided extractor.

`accepted` establishes release verification and installation compatibility.
`execution_ready` remains false, including after lock recheck: the adapter still
owns draining/quiescence, complete matched backup and off-host receipt, exact-image
restoration rehearsal, K292 restore-before-reopening, grants/readiness checks and
K293 administrator acceptance. Preflight evidence alone cannot authorize those
transitions. The verifier stores no signing secrets; K294 owner custody applies.

## Plan and apply

From the Filterest installation root, run `./filterest release publish` with
`--expect-version <version>`, `--published-commit <full-commit>`,
`--assets-dir /absolute/path/to/final-assets`,
`--owner-approval /absolute/path/to/owner-approval.json`, and `--json`. Read
`app/VERSION_APP` and use the exact reviewed published identity commit.
For signed publication, supply `--trust-policy /protected/operator-trust.json`
and `--minimum-trust-policy-revision <retained-floor>` instead of the approval
file. A signature entry or either trust option selects signed verification;
missing or invalid signatures/trust refuse rather than falling back to unsigned.

Before any remote read, both modes check the working tree's `CHANGELOG.md`.
Publication stops if entries remain under Unreleased, the latest version section
is missing, empty or malformed, or its date differs from the candidate's
creation date in Europe/Helsinki. A future Helsinki date also blocks publication.

Planning performs local verification and GitHub/Git remote reads. It does not
push, create a local tag, create a release, upload, change Actions settings, or
deploy anything. Long option names must be complete. The target defaults to
this installation; `--target` explicitly selects another standalone checkout
without copying or reconstructing it.

To perform the authorized publication, repeat the same command with `--apply`.
An existing local or remote version tag, or a GitHub release for that tag,
always stops the command. There is no force, clobber, overwrite, delete or
automatic resume mode.

Before writing, publication verifies:

- The current branch is `main`, HEAD is the supplied full commit, the working
  tree is clean, and both fetch and push use one approved GitHub URL for the
  repository.
- The candidate/published history, current compatibility record, bootstrap,
  release ledger, build identity and expected version agree.
- Unsigned publication requires the bound owner chat-approval record. Signed
  publication uses independent live composition trust to authenticate the exact canonical manifest
  before its instructions are interpreted. Missing, revoked, expired, rolled-back
  or wrong-composition trust stops publication before any remote mutation.
- The complete directory equals the manifest artifact inventory plus manifest
  and, when signed, detached signature envelope. Native assets retain the [Linux asset contract](BUILDING_LINUX_ASSETS.md);
  checksums, notices, complete source/archive membership, migration hashes,
  Go dependencies, binary Git identity, platform/ABI and OCI manifest/config/layer
  digests and identity labels are checked again. Public publication refuses
  private composition payloads. A bare native asset set is insufficient.
- The authenticated GitHub account is the `owner` in `repo_details.json`. Every owned repository,
  including private and archived repositories, has Actions disabled except the
  approved `<owner>/try_it_html` exception. Pagination, authentication and
  unknown settings fail closed. The account response must prove a classic or
  OAuth token with the `repo` scope, which can enumerate all owned private
  repositories. Fine-grained or narrower tokens are refused when full account
  visibility cannot be proved; the tool never widens token permissions itself.
- The remote `main` commit can fast-forward to P, and the version tag/release is
  absent. If the remote commit is unavailable locally, fetch and reconcile it
  first; a failed read is never treated as an empty remote.

## Remote sequence and receipt

The command repeats its preflight, then pushes the exact main and version-tag
refs together with a normal atomic Git push. It does not create a local tag.
The pushed source includes the cumulative `CHANGELOG.md` and the current
`app/docs/publication/RELEASE_NOTES.md`. The command reads the remote refs back, creates a draft release using reviewed source
release notes, and uploads the exact verified files without overwrite flags.
Every uploaded asset's name, size and available server digest are checked, then
every downloaded byte is checked for exact size and SHA-256. Complete filename
equality includes manifest and any supplied detached signatures. Source, owner authorization,
payloads and account policy are checked again before publishing the
draft. A final readback verifies public release state, tag, branch and all asset
hashes.

Only that complete readback reports `publication_verified: true`. Keep the
successful JSON output as an ignored local receipt, for example under
`data/release/<version>/`. It contains the source-history bindings, final binary
metadata, `signing_status`, owner chat approval (unsigned) or signature
fingerprints/trust revision (signed), composition, complete local
inventory, account-policy inventory and remote asset hashes. A local ledger's
published identity alone does not prove that GitHub publication succeeded.

If any step fails, the error reports the last attempted remote phase and any
known release ID. A timeout may mean an operation succeeded remotely even when
the response was lost. The tool does not delete a draft, retract a tag, undo a
push, or overwrite assets. Inspect the reported remote state and retain the
failure evidence. A rerun will stop on the existing tag/release so that partial
state cannot be silently replaced.

The account audit is also available independently through
`python3 app/server_tools/release/github_actions_policy.py --owner "$(python3 app/server_tools/lib/repository_details.py owner)" --allow-enabled "$(python3 app/server_tools/lib/repository_details.py owner)/try_it_html" --json`.

This publication changes source and release-file storage only. Customer-site
updates retain their separate target selection and recovery procedure.
