<!-- Maintenance_Browsing_Browser_Test.md -->
<!-- Reproduces the synthetic standby/browser release check without site data. -->
<!-- Connects the native PostgreSQL fixture, production frontend and Chromium. -->
<!-- Documents scope and exact schema assertions for future release checks. -->

# Disposable browsing regression

This opt-in test creates a fresh native PostgreSQL16 primary from this checkout's public bootstrap, then takes a physical standby. It tests original basic/admin/guest role paths, an expired sign-in, a PostgreSQL-rejected UPDATE and ordinary browser behavior. It never uses an installed site or a production database. PostgreSQL listens only on a private Unix socket; HTTP listens on ephemeral loopback. Browser requests outside that exact loopback origin are blocked. The test removes its clusters and closes Chromium.

The synthetic basic and guest groups are explicitly granted the independent article-presentation UI route **before** the standby copy; this is fixture setup, not an operator instruction. Existing private-dataset denial is still checked. Browser sessions are signed fixture cookies, not real user credentials. Separate session tests cover cold source-cookie derivation.

Requirements: local PostgreSQL16 executables/extensions used by the public bootstrap, Go/Node dependencies already installed, and a local Playwright Chromium. Build the production frontend into its normal document path first:

```sh
npm run build -- --outDir dist
```

Run from `app/`, with a new absolute output directory whose parent exists:

```sh
FILTEREST_TEST_DISPOSABLE_POSTGRES=1 \
FILTEREST_TEST_STANDBY_BROWSER=1 \
FILTEREST_TEST_BROWSING_SCHEMA=9.13.19 \
FILTEREST_TEST_BROWSER_OUTPUT=/tmp/filterest-browsing-proof-unique \
LOG_FORMAT=text \
go test ./backend/core_components/application_runtime -run '^TestStandbyAuthenticatedBrowsingPostgres$' -count=1 -v
```

If the installed browser differs from Playwright's default, set `FILTEREST_TEST_CHROMIUM_PATH` to its exact executable. `FILTEREST_TEST_BROWSER_SCRIPT` is an optional absolute override for a reviewed development probe; otherwise the maintained `testing/browser/standby_browsing_probe.cjs` runs. No browser download occurs in the test.

The expected schema must equal the actual fixture ledger. Current bootstrap defaults to 9.13.19. A preserved 9.6.27 checkout keeps 9.13.18; the preserved 9.6.18 source rehearsal checkout uses 9.13.10 and a 9.6.19 checkout uses 9.13.11, with the same opt-in runner and `FILTEREST_TEST_BROWSING_SCHEMA` set to that version; this does not relabel or downgrade a current fixture. All four mode strings still pass the application's explicit compatibility check. Testing the exact published target image against a captured previous-schema site remains a separate release gate.

The JSON proof records the observed schema, actual Chromium version, each assertion and unexpected 503 responses. Screenshots show synthetic content only. Checks include direct dataset navigation, real text search, article click/refresh, RSS, original per-role API behavior, guest CSRF+structured POST read, unavailable login/write responses, FI/EN copy, visible notice geometry/hit-testing without covered controls, and an ordinary profile form draft surviving a refused save. A successful current fixture test does not prove a real site's full customized UI or an already-open old-release browser tab.
