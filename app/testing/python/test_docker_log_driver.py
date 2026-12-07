"""Verify the reviewed container log policy against the current settings reader.
Connect the existing isolated runner fixture to config-only Compose rendering.
Cover quoting, competing assignments, inherited values and late invalid edits.
Keep real engines, operator settings and database access outside these tests.
"""

from __future__ import annotations

import json
import os
import shutil
import stat
import subprocess
import unittest

import test_docker_deployment_settings as deployment
import test_filterest_docker_runner as runner_tests

RUNNER = runner_tests.RUNNER
ERROR = "FILTEREST_LOG_DRIVER must be empty (Docker's default) or journald"


class DockerLogDriverTests(unittest.TestCase):
    setUp = deployment.DockerDeploymentSettingsTests.setUp
    write_settings = deployment.DockerDeploymentSettingsTests.write_settings
    existing_settings = deployment.DockerDeploymentSettingsTests.existing_settings
    run_unchecked = deployment.DockerDeploymentSettingsTests.run_unchecked

    def real_compose(self) -> dict[str, str]:
        real = shutil.which("docker")
        if real is None or subprocess.run([real, "compose", "version"], capture_output=True).returncode:
            self.skipTest("config-only Docker Compose CLI required")
        return {"FILTEREST_DOCKER_TEST_REAL_DOCKER": real}

    def compose_alone(self, text: str) -> str:
        """Render synthetic settings with no checked log driver exported."""
        real = self.real_compose()["FILTEREST_DOCKER_TEST_REAL_DOCKER"]
        settings = self.root / "compose-alone.env"
        settings.write_text(text)
        rendered = subprocess.run(
            [real, "compose", "--file", str(self.root / "compose.yml"), "--env-file", str(settings),
             "--project-name", "synthetic", "config", "--format", "json"],
            env={"PATH": os.defpath, "HOME": os.environ["HOME"],
                 "DOCKER_HOST": "unix:///nonexistent-filterest-test-engine",
                 **{key: "synthetic" for key in ("DB_ADMIN_PASSWORD", "DB_READONLY_PASSWORD",
                    "DB_CONFIDENTIAL_PASSWORD", "DB_BASIC_PASSWORD", "DB_GUEST_PASSWORD",
                    "SESSION_KEY", "SESSION_SECRET_KEY")}},
            capture_output=True, text=True, check=True)
        return json.loads(rendered.stdout)["services"]["app"]["logging"].get("driver", "")

    def test_quotes_comments_exports_and_last_assignment_keep_current_grammar(self) -> None:
        cases = (
            ("", ""), ("FILTEREST_LOG_DRIVER=\n", ""),
            ("FILTEREST_LOG_DRIVER=journald\n", "journald"),
            ("FILTEREST_LOG_DRIVER='journald'\n", "journald"),
            ('FILTEREST_LOG_DRIVER="journald" # comment\n', "journald"),
            ("  export FILTEREST_LOG_DRIVER = journald\t# comment\n", "journald"),
            ("FILTEREST_LOG_DRIVER=json-file\nFILTEREST_LOG_DRIVER=journald\n", "journald"),
            ("FILTEREST_LOG_DRIVER=journald\nFILTEREST_LOG_DRIVER=\n", ""),
        )
        for text, expected in cases:
            with self.subTest(text=text):
                self.env_file.parent.mkdir(exist_ok=True)
                self.env_file.write_text("FILTEREST_EDGE=host-proxy\n" + text)
                self.fixture.run_runner("setup")
                self.fixture.run_runner("start")
                self.assertIn(f"up-log-driver FILTEREST_LOG_DRIVER={expected}\n",
                              self.fixture.docker_log.read_text())
                self.fixture.docker_log.unlink()

    def test_the_checked_log_driver_is_the_one_compose_uses(self) -> None:
        real = self.real_compose()
        # Compose reads these as json-file; the runner's canonical assignment wins.
        for text in (
            "FILTEREST_LOG_DRIVER=journald\nFILTEREST_LOG_DRIVER: json-file\n",
            "FILTEREST_LOG_DRIVER=journald\nSITE_NAME='Example\nsite' FILTEREST_LOG_DRIVER=json-file\n",
        ):
            with self.subTest(text=text):
                self.assertNotEqual(self.compose_alone(text), "journald")
                self.env_file.parent.mkdir(exist_ok=True)
                self.env_file.write_text("FILTEREST_EDGE=host-proxy\n" + text)
                self.fixture.run_runner("setup", extra_environment=real)
                self.fixture.run_runner("start", extra_environment=real)
                calls = self.fixture.docker_log.read_text()
                self.assertIn("up-log-driver FILTEREST_LOG_DRIVER=journald\n", calls)
                self.assertIn("up-log-drivers journald journald\n", calls)
                self.fixture.docker_log.unlink()

    def test_invalid_values_stop_setup_start_and_update_preflight_before_writes(self) -> None:
        refused = (
            "FILTEREST_LOG_DRIVER=json-file\n", "FILTEREST_LOG_DRIVER=local\n",
            "FILTEREST_LOG_DRIVER=journal\n", "FILTEREST_LOG_DRIVER=Journald\n",
            "FILTEREST_LOG_DRIVER='journald '\n",
            "FILTEREST_LOG_DRIVER=journald\nFILTEREST_LOG_DRIVER=json-file\n",
            "FILTEREST_LOG_DRIVER=${FILTEREST_GIT_COMMIT:+json-file}\n",
            "INSTANCE_NAME=journald\nINSTANCE_NAME: json-file\nFILTEREST_LOG_DRIVER=${INSTANCE_NAME}\n",
            # The current line reader also sees canonical assignments inside multiline quotes.
            "FILTEREST_LOG_DRIVER=journald\nFILTEREST_TEST_NOTE='first\nFILTEREST_LOG_DRIVER=json-file\nlast'\n",
        )
        for text in refused:
            for action in ("setup", "start", "update-preflight"):
                with self.subTest(text=text, action=action):
                    before = self.existing_settings() + text if action == "update-preflight" else text
                    self.env_file.parent.mkdir(exist_ok=True)
                    self.env_file.write_text(before)
                    self.env_file.chmod(0o640)
                    result = self.run_unchecked(action)
                    self.assertNotEqual(result.returncode, 0)
                    self.assertIn(ERROR, result.stderr)
                    self.assertNotIn("json-file", result.stdout + result.stderr)
                    self.assertEqual(self.env_file.read_text(), before)
                    self.assertEqual(stat.S_IMODE(self.env_file.stat().st_mode), 0o640)
                    for directory in ("keys/tls", "keys/filterest_runtime", "data", "config", "backups"):
                        self.assertFalse((self.root / directory).exists(), directory)
                    if self.fixture.docker_log.exists():
                        calls = self.fixture.docker_log.read_text()
                        self.assertNotIn(" up ", calls)
                        self.assertNotIn(" stop", calls)
                        self.assertNotIn(" down", calls)
                        self.fixture.docker_log.unlink()

    def test_inherited_override_and_late_invalid_edit_cannot_reach_up(self) -> None:
        self.write_settings(FILTEREST_EDGE="host-proxy", FILTEREST_LOG_DRIVER="journald")
        self.fixture.run_runner("setup")
        before = self.env_file.read_bytes()
        failed = self.run_unchecked("start", FILTEREST_LOG_DRIVER="")
        self.assertNotEqual(failed.returncode, 0)
        self.assertIn("Inherited FILTEREST_LOG_DRIVER", failed.stderr)
        self.assertEqual(self.env_file.read_bytes(), before)
        self.assertFalse(self.fixture.docker_log.exists())
        environment = self.fixture.environment({"FILTEREST_DOCKER_RUNNER_LIBRARY_ONLY": "1",
                                                "RUNNER_PATH": str(RUNNER)})
        late = subprocess.run(["bash", "-c", 'source "$RUNNER_PATH"\n'
                               'printf "FILTEREST_LOG_DRIVER=json-file\\n" >> "$ENV_FILE"\n'
                               'compose up --detach\n'],
                              env=environment, capture_output=True, text=True, check=False)
        self.assertNotEqual(late.returncode, 0)
        self.assertIn(ERROR, late.stderr)
        self.assertFalse(self.fixture.docker_log.exists())

    def test_every_compose_command_gets_checked_value_and_recovery_keeps_default(self) -> None:
        self.write_settings(FILTEREST_LOG_DRIVER="'journald'")
        environment = self.fixture.environment({"FILTEREST_DOCKER_RUNNER_LIBRARY_ONLY": "1",
                                                "RUNNER_PATH": str(RUNNER), "FILTEREST_LOG_DRIVER": "local"})
        completed = subprocess.run(["bash", "-c", 'source "$RUNNER_PATH"\n'
            'run() { printf "%s:%s\\n" "${9:-}" "${FILTEREST_LOG_DRIVER-<unset>}"; }\n'
            'for action in up ps images logs exec stop down; do compose "$action"; done\n'
            'printf "FILTEREST_LOG_DRIVER=json-file\\n" >> "$ENV_FILE"\n'
            'for action in ps images logs exec stop down; do compose "$action"; done\n'],
            env=environment, capture_output=True, text=True, check=True)
        self.assertEqual(completed.stdout.splitlines(),
                         [f"{action}:journald" for action in ("up", "ps", "images", "logs", "exec", "stop", "down")]
                         + [f"{action}:" for action in ("ps", "images", "logs", "exec", "stop", "down")])
        self.assertFalse(self.fixture.docker_log.exists())
