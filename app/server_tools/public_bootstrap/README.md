# Filterest Public Bootstrap Seed

This directory belongs to the canonical Filterest public source tree. Its
README and reviewed fixture inputs are maintained source; schema, seed,
manifest, and review files are derived release artifacts.

It contains a curated schema skeleton plus small synthetic seed rows so a
local Filterest checkout can bootstrap its own database instead of borrowing a
running non-public release-source backend or non-public bootstrap archive. The
seed rows are placeholders for setup and smoke testing, not production data. The
generated seed is assembled only from the reviewed SQL and fixture files in
this directory. No external test fixture, private source, or live database is
an input. The base schema and seed were retained from the already reviewed
public package when their source ownership moved here.

The generated seed also records a migration-ledger baseline for every public
migration file whose effects are already present in that bootstrap. A fresh
installation therefore starts from the packaged schema state instead of
replaying historical migrations. Existing installations do not import a new
bootstrap during upgrades, so migrations added after their own baseline still
run normally. The manifest binds this filename list to the exact migration-file
hashes and the bootstrap audit rejects drift. The ledger stores those source
hashes with `bootstrap_baseline` outcome and `bootstrap` provenance. This proves
the packaged baseline, not that each historical SQL file was executed. Existing
unverified rows are never filled by a new bootstrap. The
[Developer Guide](../../docs/instructions_and_documentation/DEV_GUIDE.md#migration-execution-evidence)
owns the execution-evidence vocabulary and legacy upgrade rules.

The seed's last statement is one acceptance block, so an import is accepted whole
or not at all. It requires the completion marker of every included file that
declares one (`-- COMPLETION_MARKER: <name>`, a `completed` row in
`system_data_repair_records`), runs every declared final check
(`-- FINAL_CHECK: <schema>.<function>()`, each returned row is a contradiction),
and only then writes the migration ledger and the version row. Its insert is the
ledger's only write: the bootstrap audit refuses any other mention of
`system_schema_migrations` in the seed, whatever its letter case, spacing,
comments, quoting, qualification or escaping (only the dataset registry's rows may
hold the name as a quoted value), and any mention in the schema outside the
table's reviewed definition. Unicode and numeric escapes, which can spell a name
without its letters, are refused in both files. Lexical whitespace follows
PostgreSQL's scanner: space, tab, LF, CR, form feed and vertical tab. String
continuations require a newline and may contain line comments; nested block
comments count as whitespace between SQL tokens, outside those continuations.
This promise concerns the ledger name in static spellings; dynamic SQL, psql
variables and included files remain outside this text audit. Every import path
runs both files with `ON_ERROR_STOP`, so a failed statement or check leaves no
ledger and no version behind. The generator refuses to publish when a public
migration numbered after 20260929000006 (the record of DB 9.9.2) is in no
bootstrap list, when a schema-phase or data file lacks a completion marker, or
when a final check names a function the bootstrap does not create; the previous
artifacts then stay as they were. Before publishing, the generator also checks
static table/column/constraint, index and function declaration names in recent
migrations and assembled SQL against PostgreSQL 16's reserved and type/function
keywords. Prefer renaming a conflicting name; existing quoted names remain legal.
This offline check skips SQL bodies and does not replace disposable-PostgreSQL
installation and replay checks. Release records (`*_record_database_release_*`)
are not run here: the block writes the version row of the version it is built for.

Classification headings are empty in the public seed, as are the existing values
and assignments. The 9.10.0 package includes the heading schema, Finnish and
English labels, and protected registry metadata through the same upgrade files.
Acceptance requires both `wl103_row_group_classifications` and
`wl103_row_group_classifications_registry`. Vocabulary and assignments belonging
to a site are administrator-managed content, never public fixture data.

WL132's account-name migration runs in the schema phase after row-actor support.
It copies existing public names unchanged into confidential login names, assigns
`admin_<n>` display names to existing administrators (`auto_<n>` for API-only
administrators), and creates serialized name protections in one
atomic statement. The acceptance block requires its `k116_login_names` completion
marker and an empty `app_check_login_name_protections()` result. The ordinary-account
setting `display_name_may_equal_login_name` defaults to true; changing it to false
preserves existing equal names until a name changes. The reviewed base seed and
the migration both preserve a previously saved setting. Before an upgrade, run
`app/server_tools/scripts/login_name_dry_run.sql` as a read-only query with a role
that can read credentials; its results contain counts, account ids and trigger
names without account names or credential values.

Numbering follows account-id order and skips existing display and login names.
An administrator's login name and password remain unchanged; a matching full
name follows the display rename, the account's stale search vector is cleared,
and old sign-ins end. Ordinary accounts keep their display names. Any preflight
failure rolls the migration back as a whole. Historic, already public names in
logs, discussions and search/embedding copies remain; this upgrade does not
erase history. An old cookie loses its former-name fields on its next save.
See the [account-name rules](../../docs/instructions_and_documentation/Permission_Model.md#account-names-and-account-maintenance).

The three reviewed walkthrough images and the user-approved service, risk, and
ticket starter images remain immutable fixture inputs under `source/fixtures/`.
The runtime-media manifest declares a monotonic materialization revision. On
the first startup for a strictly newer revision, Filterest creates only missing
row-scoped copies under the mutable installation data root and records the
completed revision under `data/bootstrap/`. The same or an older revision is
not run again, so an operator's later deletion remains in force. Existing
runtime files are never overwritten, and runtime media is never tracked in the
public source. Intentionally offering new missing fixture copies requires an
explicit materialization-revision increase.

If you need to change the public bootstrap schema or seed rows, change the
reviewed inputs and regenerate the derived artifacts. Do not treat ad-hoc edits
in a local Filterest database as durable source changes.

## Platform timestamp conversion (unreleased DB 9.11.0)

Migration `20261009000080` zones every naive column in its explicit platform
table scope, including restricted-schema tables and embedding children of managed
hosts. Fresh sources declare zoned timestamps directly. The fast early refusal in
[`timestamp_schema_validator.py`](timestamp_schema_validator.py) checks the static
spellings it knows before generation replaces artifacts, including Unicode-quoted
identifiers, precision, qualified types, SETOF and RETURNS TABLE outputs. Quoted
column and table names remain legal. This text check skips SQL bodies and cannot
prove every SQL spelling. The authoritative check is the disposable PostgreSQL
catalog proof in
[`test_managed_timestamp_catalog_postgres.py`](../../testing/python/test_managed_timestamp_catalog_postgres.py):
it regenerates and loads the public bootstrap, then follows resolved type OIDs
through arrays, recursive domains and composite fields in every application
schema. It checks table, view, materialized-view and composite columns, domains,
and the arguments and results of functions, procedures, aggregates and window
functions, including SETOF and TABLE outputs.
Only the 11 explicitly named site-owned columns deferred to batch 3b may remain;
the current public bootstrap contains none. Its injected-source positive control
proves the same finder detects declarations outside the text guard's scope.
Run it with `FILTEREST_TEST_DISPOSABLE_POSTGRES=1` under the shared PostgreSQL
suite lock (`/tmp/filterest_pg_suites.lock`). The acceptance block
requires `wl167_managed_timestamp_zones` and the empty timestamp final check.
Site-owned datasets, showcases, assets and their embedding children are excluded.
The migration ledger has always been zoned and retains its reserved bootstrap
definition; the catalog proof covers it without a conversion.
Dependent ordinary views retain their INSTEAD OF triggers and rules in the
default origin state. PostgreSQL 16 supports enabled-state changes only on
tables; nondefault table trigger states are restored, while an unrestorable
captured rule or trigger state refuses the migration before any object removal.
Dependent materialized views are refused before conversion rather than rebuilt.
The [Table Creation Protocol](../../docs/instructions_and_documentation/Table_Creation_Protocol.md)
owns timestamp interpretation and consumer formats.

## Dataset appearance cutover (unreleased DB 9.11.0)

Migration `20261009000060` extends the private appearance table before seeds;
`20261009000061` then backfills every seeded or existing registry UID from the
normalized legacy cover. Existing card overrides preserve explicit equality.
Unexpected legacy overrides refuse the upgrade before any conversion. Each
existing row advances once; new rows start at revision 1. Completion requires
complete owned values, valid masks, permitted overrides, unchanged effective
appearance and the removal of cover values from active site storage.

The public site contract contains seven site values, nine overridable defaults
and the separate article timestamp setting. Dataset snapshots additionally
carry all 28 owned tab values, sparse overrides, sources and both revisions.
New datasets can read definition defaults without creating a row; their first
successful save materializes the complete tab map. A backfill replay preserves
version-two values and revisions. The final bootstrap acceptance runs both the
storage and three-place data checks before recording its baseline or version.

Take and verify a recovery backup before cutover. A failed migration transaction
records no completion and rolls back its own writes. After independent covers
have been edited, version one cannot represent them. A completed downgrade
requires restoring matching pre-upgrade application and database state; never
silently collapse edited covers into one shared cover.

## Credential Boundary

The public bootstrap seed creates only the technical guest identity needed for
anonymous browsing; it does not ship a reusable admin password or any reusable
ordinary-user password. On first browser
access, Filterest opens a two-section form where the installation owner first
chooses the visible environment purpose and sign-in verification method, then
sets the site identity and creates the administrator's private login name,
public display name, email address,
and password. The saved site identity replaces Filterest and deployment-domain
defaults across normal browser-facing pages after setup. Email
verification uses Postmark and requires a separately created free Postmark
account; password-only, fixed-PIN, and standard TOTP authenticator methods do
not require an email delivery provider for sign-in.

The server-owned `first_run` setting and absence of a login-ready admin must
both be true before the form is available. The environment purpose, selected
user-owned verification factor, account, hashed password, administrator
membership, saved site identity, and transition of `first_run` to false are
committed in one database transaction. The visible DEV/TEST/QA purpose cannot downgrade a
production-locked binary. Existing installations and completed setups fail
closed and redirect to normal login.

The generated-credential helper remains available only to the isolated,
disposable automated preview when
`FILTEREST_AUTOMATED_PREVIEW_INITIAL_ADMIN=1` is set. It is not the normal
installation flow and does not define production authentication behavior.

First Run asks for both the private login name and public display name, with
editable suggestions from the shared site-slug rule and display-name allocator.
It also asks whether ordinary users may use equal names (preselected yes) and
saves the choice with the account in one transaction. Missing setting rows refuse
setup. Administrator names always differ.

Sign-in uses the private name without case sensitivity; public account lists
and search use the display name. Ordinary users may publish the same value as
both names when the site setting allows it. The Account profile offers
password-confirmed login-name changes and **Sign out other devices**; both keep
the current sign-in while invalidating the account's other sign-ins. An
administrator can change another account's name through the dedicated API,
ending all that account's sign-ins. Program accounts keep their fixed login
names and use `auto_<n>` public names; their provisioning and password rotation
are documented in [Program Accounts](../../docs/instructions_and_documentation/Program_Accounts.md).

The isolated preview helper defaults to `admin_<site_slug>` for sign-in and
allocates `admin_<n>` for display. `--login-name` overrides the sign-in suggestion;
invalid/reserved names and numeric-only default slugs fail before any write.
Its owner-only credential handoff contains both names and the account id; neither
name is printed in bootstrap status output.

An installation that has already completed setup but has lost every usable
administrator — for example a restored or rebuilt site — is not returned to this
form. The operator-only recovery command restores an existing administrator, or
creates one under the same protections when none is usable, writing the same
account definition this form writes. The repository's `SECURITY.md` is the
canonical description of both modes.

Before a public GitHub release, review the schema boundary and seed contents
against the publication checklist.

## Rebuild from the public checkout

From a standalone Filterest root, run:

    python3 app/server_tools/public_bootstrap/generate_bootstrap.py --snapshot
    python3 app/server_tools/public_bootstrap/generate_bootstrap.py --snapshot --check
    python3 app/server_tools/public_slice_export/audit_public_bootstrap.py --target .

The command reads app/VERSION_APP and app/VERSION_DB by default. For release
assembly, --target, --app-version and --db-version select a staging root and
explicit planned versions. It writes schema.sql, seed_data.sql and manifest.json;
it does not initialize or modify a database. Every recorded source-file hash
resolves to a file shipped in the same public checkout. The historical
filterest/ prefix in manifest evidence keys identifies canonical source
ownership; remove that prefix when locating a file in a standalone checkout.
The `--check` mode rebuilds into temporary staging and compares all three output
files byte-for-byte, refusing stale files without replacing them. The current
compatibility schema snapshot must be copied from generated `schema.sql` and
checked for byte equality; the contract-type generator has its own `--check`.

The group-ID repair (`20261210000001_complete_user_group_id_generation.sql`)
runs once in `release_data_migrations`, after the explicit group seed IDs and
before bootstrap acceptance records the version and migration baseline. It is
the same transaction body used for upgrades: only a missing allocator receives
a new table-owned sequence above the existing maximum ID. Existing IDs,
identities and opaque site defaults are preserved; conflicting definitions
refuse acceptance. The completion marker is required before bootstrap succeeds.
Because this allocator depends on seeded IDs, its DDL belongs to this post-seed
phase rather than a second implementation in `schema.sql`; the versioned schema
snapshot still follows the byte-equality contract above. The separate release
owner records version 9.13.19 for upgrades; bootstrap records its selected
version only after acceptance. The allocator tests cover both paths and restore.

The K124 comment cleanup migration defines its routines before registry seeding
and attaches row-delete triggers only after the datasets and their stable keys
exist. The same migration attaches new registrations transactionally on a
running installation. This covers registered, owner-managed ordinary tables
in `public` with one numeric primary key named `id`, apart from the dedicated
comment store and reviewed account tables. Views, partitions, foreign-owned
relations, other namespaces and ambiguous row identities are not inferred.
The migration never sweeps old orphans and does not use dataset-wide chats as
row records. The runtime grant auditor and portable restore share the reviewed
owner-only delete-trigger identity.

The identity table (`system_database_identity`) is schema owned by migration
`20261009000079`; its rows are installation state and never public seed data.
Native setup invokes the migration before inserting the first row when empty.
Keeping that row in setup preserves its installation-specific versions and note;
upgrades and bare bootstrap imports must not invent a competing identity.

The namespace migration owns schema and refusal copy in one file. Its `-- BOOTSTRAP_LANGUAGE_SEED` marker lets the generator include schema before the registry seeds and language copy after the language catalogue exists. The full migration still owns its baseline digest and upgrade transaction. `--check` compares all three artifacts without replacing them; `--snapshot` includes the selected DB snapshot in generation and checking.

Maintain base.schema.sql and base.seed.sql alongside the smaller companion SQL
sources. A new migration may be recorded in the bootstrap baseline only after
its resulting schema or seed behavior is included in these reviewed inputs.

Third-party notices can also be rebuilt entirely from this public checkout
after installing its dependencies and building its browser assets:

    python3 app/server_tools/public_slice_export/generate_third_party_notices.py --target .

That tool inventories the public module, package and asset sources. No private
release script or sibling checkout is required.
