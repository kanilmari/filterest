"""Keep the development tools folder out of the runnable Filterest product.

Bridges the folder's README promise with the files that build, install and run
Filterest. Exists so a tool of any maturity can live in public source while the
application, installation, Docker images, release bundles and supported
commands never depend on it.
"""

from __future__ import annotations

from pathlib import Path
import re
import subprocess

import pytest


INSTALLATION_ROOT = Path(__file__).resolve().parents[3]
DEVELOPMENT_ROOT = "app/server_tools/development/"

# Files that implement the isolation itself may name the folder. Documentation
# under app/docs/ may describe it too; nothing that builds or runs may.
ISOLATION_FILES = frozenset(
    {
        ".dockerignore",
        "app/.dockerignore",
        "app/vitest.config.mjs",
        "app/testing/python/test_development_tools_boundary.py",
    }
)
# filterest_paths.render_dockerignore_files copies app/.dockerignore, with its
# exclusion line, into one ignore file per Dockerfile.
GENERATED_IGNORE_FILE = re.compile(r"app/docker/Dockerfile[^/]*\.dockerignore")
DOCUMENTATION_PREFIX = "app/docs/"

# Ways a file can reach the folder: a written path or dotted import, a path
# composed from parts, a join that continues below a "development" part (also
# across lines), a relative climb, or a relative import. A text check cannot
# rule out every dynamically built path; review covers what it cannot see.
FOLDER_REFERENCE = re.compile(
    r"server_tools[/.]development\b"
    r"""|server_tools["']?\s*[/,]\s*["']development\b"""
    r"""|["']development["']\s*/\s*["']"""
    r"""|join\((?:[^()]|\([^()]*\))*?["']development["']\s*,\s*["']"""
    r"|\.\./development/"
    r"|^\s*from\s+\.+development\b",
    re.MULTILINE,
)
# `from . import a, development as b` and its parenthesised, multi-line form.
RELATIVE_IMPORT = re.compile(r"^\s*from\s+\.+\s+import\s+(\([^)]*\)|[^#\n]+)", re.MULTILINE)


def imports_development_relatively(text: str) -> bool:
    """Tell whether a relative import names the module `development` itself."""
    for match in RELATIVE_IMPORT.finditer(text):
        names = match.group(1).strip("()")
        for item in names.split(","):
            words = item.split("#")[0].split(";")[0].split()
            if words and words[0] == "development":
                return True
    return False


def reaches_folder(text: str) -> bool:
    return bool(FOLDER_REFERENCE.search(text)) or imports_development_relatively(text)


def tracked_files() -> list[str]:
    """List the checkout's tracked files, or skip outside a Git checkout."""
    completed = subprocess.run(
        ["git", "-C", str(INSTALLATION_ROOT), "ls-files", "-z"],
        capture_output=True,
        check=False,
    )
    if completed.returncode != 0:
        pytest.skip("the development tools boundary is checked from a Git checkout")
    return [name for name in completed.stdout.decode("utf-8").split("\0") if name]


def read_text(relative: str) -> str | None:
    path = INSTALLATION_ROOT / relative
    if path.is_symlink() or not path.is_file():
        return None
    try:
        return path.read_text(encoding="utf-8")
    except UnicodeDecodeError:
        return None


def test_folder_states_its_boundary() -> None:
    readme = read_text(DEVELOPMENT_ROOT + "README.md")
    assert readme is not None
    assert "not part of the runnable product" in readme


def test_nothing_outside_the_folder_depends_on_it() -> None:
    offenders = []
    for relative in tracked_files():
        if relative.startswith(DEVELOPMENT_ROOT) or relative.startswith(DOCUMENTATION_PREFIX):
            continue
        if relative in ISOLATION_FILES or GENERATED_IGNORE_FILE.fullmatch(relative):
            continue
        text = read_text(relative)
        if text is not None and reaches_folder(text):
            offenders.append(relative)
    assert offenders == [], (
        "only documentation and the isolation files may name app/server_tools/development/: "
        + ", ".join(offenders)
    )


@pytest.mark.parametrize(
    "line",
    [
        'source "$ROOT/app/server_tools/development/tool/run.sh"',
        "from server_tools.development.tool import run",
        'tool = APP / "server_tools" / "development" / "tool" / "run.py"',
        'tool = SERVER_TOOLS / "development" / "tool" / "run.py"',
        'os.path.join(root, "server_tools", "development", "tool")',
        'exec "$HERE/../development/tool/run.sh"',
        "from .development.tool import run",
        "    from ..development import tool",
        "from . import development",
        'os.path.join(Path(__file__).parent, "development", "tool", "run.py")',
        'os.path.join(\n    HERE,\n    "development",\n    "tool",\n)',
        "from . import (\n    helpers,\n    development,\n)",
        "from .. import development as tools",
        "from . import development; initialize()",
    ],
)
def test_reference_pattern_catches_each_way_of_reaching_the_folder(line: str) -> None:
    assert reaches_folder(line)


@pytest.mark.parametrize(
    "line",
    [
        "./filterest setup --profile development",
        'PROFILES = ("production", "development", "test")',
        'run "$SCRIPT_DIR/development_setup.sh"',
        "Native development is the default.",
        'os.path.join("/tmp/filterest_profiles", "development")',
        "from . import development_setup as development",
    ],
)
def test_reference_pattern_ignores_the_ordinary_word(line: str) -> None:
    assert not reaches_folder(line)


def test_docker_build_contexts_exclude_the_folder() -> None:
    root_ignore = (read_text(".dockerignore") or "").splitlines()
    app_ignore = (read_text("app/.dockerignore") or "").splitlines()
    assert "/app/server_tools/development/" in root_ignore
    assert "/server_tools/development/" in app_ignore


def test_vitest_default_run_excludes_the_folder() -> None:
    config = read_text("app/vitest.config.mjs") or ""
    assert "'**/server_tools/development/**'" in config


def test_folder_adds_no_go_package_to_the_application_module() -> None:
    files = [name for name in tracked_files() if name.startswith(DEVELOPMENT_ROOT)]
    modules = {str(Path(name).parent) for name in files if name.endswith("/go.mod")}
    loose_go = [
        name for name in files
        if name.endswith(".go") and not any(name.startswith(module + "/") for module in modules)
    ]
    assert loose_go == [], "Go code here needs its own go.mod: " + ", ".join(loose_go)
