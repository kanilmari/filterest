<!-- Maintenance_Browsing.md -->
<!-- Defines the bounded reader used during an externally coordinated update. -->
<!-- Connects the normal permission pipeline to a physical PostgreSQL standby. -->
<!-- Keeps browsing separate from writer readiness and update authorization. -->

# Maintenance browsing

An operator can run a separate temporary reader while the ordinary application
is frozen for backup and restoration verification. This is an explicit startup
mode, not a live toggle on the writer and not an update command. The surrounding
operation owns the proxy, writer freeze, physical standby, packet verification,
shutdown and permission to reopen. The ordinary startup default is unchanged.

`FILTEREST_BROWSING_MODE` accepts only `standby-9.13.10`, `standby-9.13.11`,
`standby-9.13.12`, `standby-9.13.13`, `standby-9.13.17`, `standby-9.13.18` or
`standby-9.13.19`. A new database version is added to that list in its own change.
The selected value must match the database exactly; other past/future schemas
are refused. Every new connection must reach a PostgreSQL recovery instance
through a nonprivileged role. The administration pool must use the installation's
existing read-only role and password; the basic, guest, confidential and read-only
pools retain their original identities. No new grants are installed. Startup
metadata reconciliation, migrations, optional jobs, custom app registrations,
external integrations and missing media generation do not run.

`FILTEREST_BROWSING_EXPIRES_AT` is a mandatory UTC timestamp in
`YYYY-MM-DDTHH:MM:SSZ` form, at most 30 minutes ahead. The operation fixes it at
the frozen cutover and never extends it on retry. Startup converts it to a
monotonic deadline. Expiry refuses every request without reopening the writer.

The operator preserves `INSTANCE_NAME`, `DB_NAME`, session mode, session keys
and cookie settings. Because a standby has a different connection address,
`FILTEREST_BROWSING_SOURCE_DB_HOST` and `FILTEREST_BROWSING_SOURCE_DB_PORT` must
carry the captured original writer address for cookie-key derivation. They are
required in browsing mode and rejected in an ordinary writer. They do not direct
database traffic. The actual `DB_HOST` can be a private Unix socket directory.

For a networkless reader, set `FILTEREST_BROWSING_HTTP_SOCKET` to exactly
`/run/filterest-browse-http/http.sock`. The operator supplies its existing private
directory and proxy group. The listener creates a mode-0660 socket, refuses any
existing node, and removes only its own unchanged socket inode on shutdown.
This setting is rejected by ordinary writers. Normal validated proxy headers
are trusted only through that server-owned local Unix listener; the proxy must
overwrite them just as with the normal loopback deployment.

The process must have no network egress, no runner or Docker socket, and read-only
source, settings and storage mounts. Only its private HTTP socket directory and
bounded disposable runtime files may be writable. The app does not create the
standby or establish this filesystem/network isolation itself.

Only explicitly listed ordinary read routes are admitted, including a few
existing POST reads for structured permission inputs. All normal authentication,
browser binding, current credential generation, revocation, deadline, dataset,
row and column checks remain. Signed-in cookies are never renewed. Anonymous
visitors can receive a stateless guest/CSRF cookie so public browsing works.
Login, logout, settings changes, saves, uploads, AI calls, background streams and
unlisted routes return 503 with `Retry-After`, `no-store` and
`error_lang_key: maintenance_read_only_notice`. Direct HTML navigation receives
the localized browsing notice. Already-open older clients may use their older
503 presentation; no rejected save is reported as saved by the server.

Database audit and transaction-log writes are disabled in this reader. Bounded
process diagnostics identify allowed handler outcomes without copying request
values. Existing authorized media variants or originals are served without
generating new files. Emergency revocation while frozen requires withdrawing
the reader: no administrative write or logout is accepted during the freeze.

Readiness is `GET /health` plus the exact `X-Filterest-Browsing-Mode` and
`X-Filterest-Browsing-Expires-At` headers. The outer guard verifies recovery and
schema on every admitted request. `/system/ready` and `/system/health` are
excluded so a reader cannot be accepted as a ready writer.

Before opening reads, the operation must prove the standby has replayed the
writer's final LSN and retain the write freeze. Before SQL or target startup,
withdraw reads and stop the exact reader/standby instances. On any uncertainty,
keep full maintenance. Restoring write traffic remains an explicitly verified
operation; stopping or expiring a reader never performs it automatically.

The opt-in [disposable browser regression](Maintenance_Browsing_Browser_Test.md) checks the real frontend, role boundaries and refused drafts without a production installation.
