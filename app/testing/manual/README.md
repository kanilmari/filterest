# Explicit native browser rehearsal

`native_png_replay.py` runs H6's opt-in old-open-form PNG replay test without
using the normal development installation. It owns a fresh socket-only
PostgreSQL cluster, public schema/seed, synthetic administrator, private TLS and
session keys, random HTTPS loopback port and two separately built binaries.
It first enters bubblewrap's own user/network namespace, keeps the caller's
nonzero UID, and checks that its only interface is loopback and its kernel
network namespace differs from the parent's kernel identity snapshot, supplied
through a private descriptor and readonly data mount. This is diagnostic
snapshot data, not an authenticated maintenance proof or an nsfs descriptor.
The unchanged server's wildcard TLS and dev HTTP binds stay
inside that namespace. A 127.0.0.1 origin alone would not provide this boundary.
Only normal SIGTERM and process exit precede the replacement. It preserves the
old app source and all diagnostic files; public fixture cleanup stops its own
PostgreSQL and H6 removes its own dataset. No production endpoint, private
maintenance checkout, customer copy or default localhost instance is used.

Use a public Git checkout containing the A02 candidate, including the Git object
`1af33db37826aafb66b91848dd425e9206e532c5`. Extract that exact released commit into a separate directory
with `git archive`; the helper checks every baseline app blob against the Git
objects before attributing the baseline binary. Candidate attribution uses its
actual HEAD and source dirty state, so committing the candidate does not break
the command. Both app version files in this bounded rehearsal are 9.6.27:
this proves released source to A02 candidate-build replacement, not a new
release-number notification/reload path. The candidate must contain the two
A02 commits' changes. Install the project's declared Node dependencies and
matching Playwright Chromium, and use the declared Go toolchain and PostgreSQL
16 binaries with `vector` and `pgcrypto` available. `pgcrypto` is only used to
create this fixture's synthetic password. No API credentials are required.

```bash
python3 app/testing/manual/native_png_replay.py \
  --baseline /absolute/verified-public-9.6.27 \
  --node-modules /absolute/installation/data/runtime/node/node_modules \
  --environment dev \
  --output /absolute/new-private-rehearsal-directory
```

Run from the public repository. `--candidate` defaults to this checkout and
`--pg-bin` defaults to `/usr/lib/postgresql/16/bin`. The output directory must be
new. Use `PLAYWRIGHT_BROWSERS_PATH` for an installation-owned browser cache.
Linux, bubblewrap and unprivileged user/network namespaces must be available. Add
`--probe-isolation` to the same command for a credential-free check: it creates
no output directory, database, app or browser and prints only kernel namespace
and interface metadata. A missing/refused namespace is an error; no host-network
fallback exists. PostgreSQL remains non-root and no extra Chromium sandbox
exceptions are introduced by this helper.
`result.json` includes actual engine/extension versions, binary SHA/Git/Go
BuildID, browser assertions, the unchanged media byte inventory and cleanup
results. Detailed application/browser logs and generated credentials stay
owner-only in that directory. Treat them as private. No timer is installed.

The default `dev` environment follows the ordinary public E2E contract: its
existing test-mode request header is accepted only in development. It still
serves the released minified `dist` client. The fixture creates only its own
administrator and disables automatic reserved development-account creation.
It also turns the seed's global `dev_rate_limiting_off` switch off in its own
fresh database, so the rate exception is specifically the existing test header.
Actual get-results limits and that switch are recorded after each startup.
The header does not bypass credentials, OTP, CSRF, permissions or save receipts;
the ordinary loopback-development failed-login-budget policy differs from
production. The existing AI-translation endpoint also suppresses generated
translations for test-mode requests. This rehearsal does not test AI generation.
`--environment prod` compiles and runs the normal production path without a
rate-limit bypass; the artifact-attribution cleanup can then exhaust the
ordinary per-handler budget. Record a successful test body with a failed
global cleanup separately, never as a successful whole command. Neither mode
changes an existing installation or its request-limit policy.

The browser keeps the released 9.6.27 form and selected PNG open, initiates a
separate save concurrently, discards delivery only after the actual PNG POST
returned 201, requests ordinary process replacement, and retries the same form.
It checks the unchanged attempt id, rows and image records; the fixture checks
real media bytes before cleanup. It does not cover pre-9.6.27 forms without an
attempt id, a page reload that loses the in-memory File, a different release
number's client update flow, simultaneous writer startups, arbitrary schema
migrations or a two-slot rolling handover with zero error responses. Those
remain distinct qualification steps.

Before recording the browser baseline, the fixture starts and stops the
released binary normally once, then starts it again. The manual-specific
setup hook provisions one own warmup table and image relation through that
released binary's normal authenticated API and opens its H6 add-row form.
It records pre/post language-key counts, added generic keys and their complete
source inventories in `control/warmup-evidence.json`, then calls the unchanged
stock global setup. Candidate-only additions never enter that baseline.
The warmup objects stay protected by that baseline until the whole fixture's
normal PostgreSQL cleanup removes its own database. This is a warm installation
proof, not cold-first-start language-key conformance. After dropping its own confirmed
parent/child datasets the spec uses the existing strict language-key cleanup
helper, preserving baseline/shared keys and checking current sources through
the ordinary authenticated APIs. The stock global teardown is unchanged.
