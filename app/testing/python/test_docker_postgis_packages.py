# test_docker_postgis_packages.py
# Checks that the database image installs the PostgreSQL server and extensions together.
# Connects the PostgreSQL 16 database Dockerfile to its offline build contract.
# Prevents deleted APT package builds from breaking image rebuilds (J38, #896).

from pathlib import Path
import re
import shlex


APP = Path(__file__).resolve().parents[2]
DATABASE_PACKAGES = (
    "postgresql-16",
    "postgresql-16-postgis-3",
    "postgresql-16-postgis-3-scripts",
    "postgresql-16-pgvector",
)


def test_database_packages_share_an_apt_transaction() -> None:
    dockerfile = (APP / "docker/Dockerfile.db").read_text(encoding="utf-8")
    assert re.fullmatch(
        r"FROM postgres:16\.\d+-bookworm@sha256:[0-9a-f]{64}",
        dockerfile.splitlines()[0],
    ), "Use a digest-pinned official PostgreSQL 16 Bookworm base"
    for package in DATABASE_PACKAGES:
        assert not re.search(rf"\b{re.escape(package)}\s*=", dockerfile), (
            f"APT package builds for {package} can disappear from the repository"
        )
    instructions = dockerfile.replace("\\\n", " ").splitlines()
    install_runs = [
        line.strip()[4:] for line in instructions
        if line.strip().startswith("RUN ") and "apt-get install" in line
    ]
    assert len(install_runs) == 1, "Expected the database image's package-install RUN"
    commands = [shlex.split(command) for command in install_runs[0].split("&&")]
    install = next(command for command in commands if command[:2] == ["apt-get", "install"])
    assert set(DATABASE_PACKAGES).issubset(install), "Install the engine and both extensions together"
    assert "--no-install-recommends" in install
    query = next(
        (command for command in commands if command[:2] == ["dpkg-query", "-W"]), []
    )
    assert set(DATABASE_PACKAGES).issubset(query), "Print every installed database package version"
    cleanup = ["rm", "-rf", "/var/lib/apt/lists/*"]
    assert cleanup in commands, "Keep the APT list cleanup in the same RUN"
    assert commands.index(install) < commands.index(query) < commands.index(cleanup)
    check_source = "docker/check_database_extensions.sh"
    check_path = "/usr/local/share/filterest/check_database_extensions.sh"
    assert (APP / check_source).is_file()
    ignored = (APP / "docker/Dockerfile.db.dockerignore").read_text(encoding="utf-8")
    assert f"!{check_source}" in ignored.splitlines()
    assert f"COPY {check_source} {check_path}" in instructions
    assert f"RUN sh {check_path}" in instructions
