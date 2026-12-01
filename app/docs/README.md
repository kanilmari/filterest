# Filterest Documentation

Filterest documentation is maintained directly in this repository together with
its source and development tools.

- [The main README](../../README.md) describes installation, development commands,
  and the portable `app/` plus operator-directory layout.
- [The Constitution](constitution/constitution.md) defines the product principles.
- [Developer Guide](instructions_and_documentation/DEV_GUIDE.md) is the shared
  handbook for coding, testing, source boundaries and local verification.
- [Installation Update And Recovery](instructions_and_documentation/Installation_Update_And_Recovery.md)
  owns update prerequisites, authenticated recovery packets and replacement restore.
- [Maintenance browsing](instructions_and_documentation/Maintenance_Browsing.md)
  defines the bounded standby reader used by a coordinated update.
- [Log maintenance and retention](instructions_and_documentation/runtime_contract.md#log-maintenance-and-automatic-retention)
  explains the daily 90-day defaults, settings and explicit pruning commands.
- [Filterest Dictionary](instructions_and_documentation/Dictionary.md) defines
  shared English product terms and interface components.
- [Contribution guidance](../../CONTRIBUTING.md) explains how to propose changes.
- [The project model](instructions_and_documentation/Filterest_Project_Model.md)
  distinguishes current project capabilities from proposed future architecture.
- [Publishing Filterest](publication/PUBLISHING.md) separates ordinary source
  development from versioned release assembly. Other files in `publication/`
  retain release-specific evidence and review records; historical generation
  descriptions do not authorize replacing the maintained checkout.

Architecture and behaviour guides in
[instructions_and_documentation/](instructions_and_documentation/) include:

- [Feature component contract](../components/README.md) — compiled feature layout,
  registration, public asset boundaries, dependencies and removal.

- [Permission_Model.md](instructions_and_documentation/Permission_Model.md) —
  the authorization model across capabilities, datasets, scopes, rows and fields.
- [Program_Accounts.md](instructions_and_documentation/Program_Accounts.md) —
  fixed automation login names, public display names and the API credential lifecycle.
- [Frontend_Guide.md](instructions_and_documentation/Frontend_Guide.md) —
  frontend architecture, interface components, configuration and accessibility.
- [Style-package token contract](../frontend/shared/style_package/README.md) —
  shared Go/browser validation, existing-setting ownership and unchanged CSS defaults;
  package storage and publication remain later implementation slices.
- [Asset_Linking_Architecture.md](instructions_and_documentation/Asset_Linking_Architecture.md) —
  per-dataset image and attachment support, cache fields, storage and media profiles.
- [Missing_Media_Check.md](instructions_and_documentation/Missing_Media_Check.md) —
  the report of pictures and attachments whose file has left storage: what it
  checks, its settings, when it runs, its limits and what it never does.
- [Table_Creation_Protocol.md](instructions_and_documentation/Table_Creation_Protocol.md) —
  how a dataset is created and registered.
- [Payment_Architecture.md](instructions_and_documentation/Payment_Architecture.md) —
  the payment capability's structure.
- [Go_Type_Bridge_Audit.md](instructions_and_documentation/Go_Type_Bridge_Audit.md) —
  how backend types reach the browser without drifting.
- [Commit-confirmed responses](instructions_and_documentation/Commit_Confirmed_Responses.md) —
  finite-write delivery, unbounded buffering and the read/streaming exceptions.
- [SPA_Immediate_UI_Update_Inventory.md](instructions_and_documentation/SPA_Immediate_UI_Update_Inventory.md) —
  which actions update the open view without a reload.
- [Coding_Agent.md](instructions_and_documentation/Coding_Agent.md) —
  the dataset chat's coding agent: its code workspace and site assistant modes,
  `./ctl agent` and the production site-assistant runner.

Technical guides, design proposals, reference implementations, and tests live
under `app/`. A proposal describes intended behavior until its implementation
and validation are recorded; reading a design document does not make a feature
available or authorize migrating existing data.

Unimplemented features are described in
[future documentation](future_documentation/README.md). In the same change that
implements any part, move its text into normal documentation and delete the
future feature document when nothing remains unimplemented.

Database-backed development tasks and the Workline Observatory ship as
Filterest capabilities. The existing release decisions are [Publications](instructions_and_documentation/Core_Workflows.md#publications-in-the-workline-observatory), with plans, dates and publication state. Their records and local worker output belong to the
installation's ignored database and runtime storage. Optional worker commands
also need a separately installed and authenticated AI command-line client.
Project-specific applications, credentials, private data, and operational
records are not public product source.

Commands are supported here only when their implementation is present in this
repository. Normal development must not depend on a separate maintainer
repository. New contributors may clone the public repository; an established
authoritative checkout must retain its own history and local work rather than
being regenerated or replaced by another copy.

Development setup uses the Go version declared in `app/go.mod`. If that version
is absent from `PATH`, it reads the matching Linux archive checksum from the
[official Go release metadata](https://go.dev/dl/?mode=json&include=all), verifies
the downloaded archive, and only then installs the user-owned toolchain. Missing
or inconsistent release metadata and failed checksums stop setup without
replacing an existing toolchain. After correcting a network problem, rerun
`./filterest setup --profile development --dependencies-only --yes` to complete
development dependencies while preserving settings, databases and services.
