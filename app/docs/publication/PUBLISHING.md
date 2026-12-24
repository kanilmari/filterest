<!-- PUBLISHING.md -->
<!-- Defines the maintained public source and versioned release workflow. -->
<!-- Connects ordinary development with canonical preparation/build/publication guides. -->
<!-- Keeps generated payloads and operator state outside maintained source. -->
# Publishing Filterest

## Maintained source

This Git repository is the maintained source for Filterest and its development
tools. Application code, migrations, tests, product documentation, and version
contracts live under `app/`; the root contains portable launchers and project
policies. No parent or sibling source repository is required for development.

A new contributor may clone the public repository normally. Once a checkout is
the project's authoritative working repository, make durable changes and
commits there. Never regenerate or replace that checkout from another
repository, a fresh clone, an old working folder, or a release copy. Apply
reviewed changes through Git while preserving existing history and local work.
Moving the containing directory does not change GitHub repository identity.

## Ordinary source development

Use the [development commands](../../../README.md#development) after the
installation's development dependencies are ready. Review the actual diff and
run checks appropriate to the changed behavior:

```bash
git status --short
git diff --check
git diff
```

Commit an understood, bounded set of changes. Before pushing, verify the target
remote and branch and reconcile newer remote commits normally; do not rewrite
published history to hide a local directory move. Contributor submission
follows [CONTRIBUTING.md](../../../CONTRIBUTING.md).

An ordinary source commit or push does not create a version tag, replace
published release assets, or deploy a site. It need not change the application
or database version when the version contract does not call for one.
Operator-owned `config/`, `keys/`, `projects/`, `data/`, and `backups/` remain
outside tracked source. A source checkout is not a database backup.

## Versioned releases

Preparation updates the cumulative [changelog](../../../CHANGELOG.md) together
with the [release notes](RELEASE_NOTES.md) for this version. Record changes under
Unreleased. The [changelog cut](../../server_tools/release/PREPARING_RELEASES.md#changelog-cut)
assigns the version and the candidate's local date in Europe/Helsinki.

Release assembly must read the reviewed Filterest commit directly. Generated
binaries, frontend bundles, checksums, dependency notices, compatibility
snapshots, and review reports are outputs of that source; generating them must
not reconstruct or replace the maintained repository.

A versioned release binds the application and supported database versions to
the exact source commit and distributed files. Validate relevant upgrade and
recovery behavior, dependency notices, asset rights, public-source boundaries,
and the resulting runtime before publishing those files. Preserve existing
version tags and release records rather than silently moving or rewriting them.

Builds and release checks run locally. GitHub stores source, tags, and reviewed
release files; this workflow does not require GitHub Actions. A planned owned
release mirror that keeps published versions obtainable without GitHub is
described in [source code availability](../future_documentation/Source_Code_Availability.md).

## Maintainer automation status

The standalone `./filterest release verify` command runs the release source
checks on this checkout: source boundary, repository-root files, release ledger,
changelog, app/database compatibility, public bootstrap, demo media, rolling-contract
support, the database changes since the last published release and the new installation package, which it
reviews and runs in private PostgreSQL clusters, and the tracked browser bundle,
which it rebuilds from this source and compares. The standalone
`./filterest release build` command runs those checks first, then assembles
Linux server binaries, notices and checksums from this repository. Final builds
can also package exact Git source and prebuilt OCI images into a canonical
unsigned manifest; agents/build tools stop at that output. Its [build
contract and commands](../../server_tools/release/BUILDING_LINUX_ASSETS.md)
distinguish a read-only prerequisite check from an actual clean-source release build.

The standalone `./filterest release prepare` command plans and applies candidate
version, build identity, changelog, release notes and dependency notices. Its [preparation contract](../../server_tools/release/PREPARING_RELEASES.md) requires a clean reviewed source
commit for writes and preserves existing release history.

The standalone [promotion command](../../server_tools/release/PROMOTING_RELEASES.md)
verifies the clean candidate commit and its complete asset set before planning
published metadata. Commit that metadata separately, then rebuild the final
assets so their embedded Git identity matches the final release commit.
Package the final source/image bundle, have workers review and gates approve it,
then record the owner's "ok" in chat using the exact record described in
the [publication guide](../../server_tools/release/PUBLISHING_RELEASES.md).
Publication may be unsigned; optional owner signing retains its existing custody
and verification rules.

The standalone [publication command](../../server_tools/release/PUBLISHING_RELEASES.md)
plans by default. Before remote mutation it requires the bound owner chat approval
for unsigned output, or independently provisioned composition trust and owner
signatures for signed output, plus the exact complete bundle inventory.
Its explicit apply mode audits the account's GitHub Actions
settings, pushes the exact source and tag, uploads a draft, downloads and verifies
every asset, and then publishes it. Existing releases and tags are preserved.
These commands have isolated automated coverage; an actual publication still
requires a reviewed version, authenticated maintainer and a verified publication
receipt. Ordinary development and source commits remain separate operations.

Older release records, including [publication evidence](PUBLICATION_EVIDENCE.md)
and the release-specific [publication checklist](PUBLICATION_CHECKLIST.md), may
refer to a producer repository, generated candidates, source/export pairs, or
old promotion commands. Those descriptions explain historical releases; they
are not instructions to restore that source-authority model. Do not run an
old generator against the current authoritative checkout.

The maintained [release checklist](PUBLICATION_CHECKLIST.md) and
[release notes](RELEASE_NOTES.md) describe the current direct-source process.
Follow the preparation, candidate build, promotion, final rebuild, worker review,
owner chat approval and publication
sequence above. Build outputs must stay outside the maintained checkout and
operator state. A local published identity does not establish remote success;
retain the publication command's verified receipt. External orchestration must
read this source directly and preserve the same boundaries.
Then rehearse each site with the owner's approval. Unsigned 9.4.0 is deployed like
9.3.23, site by site over SSH; `verify-update` refuses unsigned managed OCI updates
and one-click signed updates need signing/trust setup first.

## Binary and dependency compatibility

Published Linux administrator binaries retain WebP support and the reviewed
host glibc/libm boundary. The current binary contract requires glibc 2.34 or
newer; its checks must cover the embedded Go version and module set for each
distributed architecture. Development toolchains and cross-compilers are
build prerequisites, not source repositories.

Dependency notices cover the release server, container server, and container
administrator-recovery binary. Shared modules retain explicit binary membership
so a dependency used only by a recovery tool is still included in the notice
inventory. See [the retained third-party review](THIRD_PARTY_NOTICE_REVIEW.md)
for the release-specific evidence.

## Public Asset Rights Boundary

The reviewed [asset-provenance register](../../server_tools/licenses/asset_provenance.json)
classifies every distributed
image and every source file that embeds third-party icon geometry. A public
candidate fails if an asset is absent from the register, its bytes change, or a
component uses the former generic first-party label without an explicit author,
rights holder, publication-rights basis, license, and owner attestation.

Filterest's project-original media is recorded in separate groups for neutral
demo placeholders, original interface SVGs, and brand or fallback graphics.
The demo placeholders are simple text images created by the human project owner
in Microsoft Paint without third-party source imagery. They are redistributed
with Filterest under GPL-2.0-or-later and require no separate attribution.
Third-party SVG sources retain their own component names, licenses, upstream
links, and exact legal-document bytes in the release license bundle.

Auth-tour screenshots are currently excluded from both source and built public
trees. Any proposed capture belongs in an ignored review area until its content
and publication rights have been reviewed. Reintroducing screenshots must not
publish user data, credentials, or another installation's private material.
