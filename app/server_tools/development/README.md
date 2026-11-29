<!-- README.md: what the development tools folder holds and what it never is. -->
<!-- Connects tools for developing Filterest with the boundary that keeps them out of the runnable product. -->
<!-- Exists so a tool can live in the public source before it is finished, without the product depending on it. -->

# Development Tools

This folder holds tools for developing Filterest. Their maturity varies: some
are used every day, some are early and incomplete. They are developed as the
need arises.

## What this folder is not

The folder is not part of the runnable product:

- the application, the installation and the update tools never use it;
- the Docker images and the built release assets (binaries, frontend bundles)
  never contain it;
- the supported commands (`./filterest`, `./ctl`, `./db`, `./db_task` and the
  others at the repository root) never call it.

It is part of the source release, like the rest of the Git tree: a release
bundle's source archive contains it.
[test_development_tools_boundary.py](../../testing/python/test_development_tools_boundary.py)
keeps this boundary.

Using a tool here grants no permission to use production targets, secrets or
paid APIs. A tool reads its settings from the operator's own configuration and
writes its output to the Git-ignored runtime home, never into the source tree.

## Layout

Each tool has its own folder:

```text
development/
  <tool>/
    README.md   what it does, how to run it, what it needs, how mature it is
    tests/      its tests
```

Run a tool by its path. Its tests are not part of the default test run
(`pytest app/testing/python`) or the release checks; run them explicitly, for
example `pytest app/server_tools/development/<tool>/tests`. Tests of
Filterest's own code belong in `app/testing/python/`, not here.

A tool leaves this folder when the product starts to depend on it (it then moves
next to the supported tools) or when nobody needs it any more (it is deleted).
