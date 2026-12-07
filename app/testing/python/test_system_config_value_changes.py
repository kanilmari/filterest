# test_system_config_value_changes.py
# What: refuses a new migration that silently changes a site's saved setting values.
# Between: app/server_tools/migrations/*.sql and the system_config rows each site's administrators own.
# Why: DB 9.2.1 reset registration_enabled to true on every site and reopened closed self-registration.
"""Keep migrations from silently overwriting a site's saved settings.

Core_Workflows.md promises that a settings migration creates missing keys and
keeps existing values; DB 9.2.3 also overwrote the administration view flags.
A later migration that writes a value column of an existing ``system_config``
row must say so on a line ``-- system-config-value-change: <reason>``, so its
review sees the intent. Migrations up to ``LAST_UNGUARDED`` are history.
"""
from __future__ import annotations

from pathlib import Path
import re

import pytest

APP = Path(__file__).resolve().parents[2]
MIGRATIONS = APP / "server_tools/migrations"
LAST_UNGUARDED = "20261207006801_record_database_release_dataset_share_image.sql"
VALUE_COLUMNS = {"json_value", "boolean_value", "text_value", "int_value"}
CONFIG = r'(?:"?public"?\s*\.\s*)?"?system_config"?(?![a-z0-9_"])'
INSERT = re.compile(rf'\bINSERT\s+INTO\s+{CONFIG}', re.I)
UPSERT = re.compile(r'\bON\s+CONFLICT\b.*?\bDO\s+UPDATE\s+SET\b', re.I | re.S)
UPDATE = re.compile(
    rf'\bUPDATE\s+(?:ONLY\s+)?{CONFIG}(?:\s+(?:AS\s+)?(?!SET\b)[a-z_][a-z0-9_]*)?\s+SET\b', re.I)
SET_END = re.compile(r'(FROM|WHERE|RETURNING)\b', re.I)
EXECUTED = re.compile(r'\bEXECUTE\s*(?:format\s*\(\s*)?$', re.I)
DECLARATION = re.compile(r'^\s*--\s*system-config-value-change:\s*(\S.*\S)\s*$', re.M)


def split_sql(sql: str) -> tuple[str, list[str]]:
    """Return the code without comments or literal contents, and the SQL run by EXECUTE.

    A semicolon or keyword inside a string or comment must neither end a
    statement nor look like a write. A literal passed straight to EXECUTE is
    code, so its unescaped text is returned for the same inspection. Dollar-quoted
    bodies stay in the code: DO blocks hold real statements.
    """
    out, executed, i, n = [], [], 0, len(sql)
    executed_end = None  # len(out) just after the last literal kept for EXECUTE
    while i < n:
        if sql.startswith("--", i):
            end = sql.find("\n", i)
            i = n if end < 0 else end
        elif sql.startswith("/*", i):
            end = sql.find("*/", i + 2)
            i = n if end < 0 else end + 2
            out.append(" ")
        elif sql[i] == "'":
            j = i + 1
            while j < n:
                if sql.startswith("''", j):
                    j += 2
                    continue
                if sql[j] == "'":
                    break
                j += 1
            body = sql[i + 1:j].replace("''", "'")
            between = None if executed_end is None else "".join(out[executed_end:])
            if between is not None and re.fullmatch(r'\s*(?:\|\|\s*)?', between):
                executed[-1] += body  # adjacent or ||-joined literal continues the same SQL
                executed_end = len(out) + 1
            elif EXECUTED.search("".join(out[-40:])):
                executed.append(body)
                executed_end = len(out) + 1
            out.append("''")
            i = j + 1
        else:
            out.append(sql[i])
            i += 1
    return "".join(out), executed


def assigned_columns(code: str, start: int) -> set[str]:
    """Column names assigned by the SET list that begins at ``start``.

    Clause words and commas count only outside parentheses, so a subquery or a
    CASE expression neither ends the list early nor looks like an assignment.
    """
    targets, piece, depth, i = set(), [], 0, start
    while i < len(code):
        char = code[i]
        if char == "(":
            depth += 1
        elif char == ")":
            depth -= 1
            if depth < 0:  # the statement sat inside a WITH (...) or other parentheses
                targets.update(_target(piece))
                break
        elif depth == 0 and (char == ";" or char == "," or (
                not code[i - 1].isalnum() and code[i - 1] != "_" and SET_END.match(code, i))):
            targets.update(_target(piece))
            piece = []
            if char != ",":
                break
            i += 1
            continue
        piece.append(char)
        i += 1
    else:
        targets.update(_target(piece))
    return targets


def _target(piece: list[str]) -> set[str]:
    left = "".join(piece).split("=", 1)[0]
    return {name.lower() for name in re.findall(r'"?([a-z_][a-z0-9_]*)"?', left, re.I)}


def writes_config_values(sql: str) -> bool:
    """True when the SQL can replace a stored value of an existing setting row."""
    code, executed = split_sql(sql)
    for match in INSERT.finditer(code):
        statement = code[match.start():].split(";", 1)[0]
        upsert = UPSERT.search(statement)
        if upsert and assigned_columns(statement, upsert.end()) & VALUE_COLUMNS:
            return True
    if any(assigned_columns(code, update.end()) & VALUE_COLUMNS for update in UPDATE.finditer(code)):
        return True
    return any(writes_config_values(body) for body in executed)


def declared_reason(sql: str) -> str | None:
    match = DECLARATION.search(sql)
    return match.group(1) if match and len(match.group(1)) >= 10 else None


def test_newer_migrations_declare_every_setting_value_change():
    names = sorted(path.name for path in MIGRATIONS.glob("*.sql"))
    assert LAST_UNGUARDED in names, "the history boundary must name an existing migration"
    undeclared = [
        name for name in names
        if name > LAST_UNGUARDED
        and writes_config_values((MIGRATIONS / name).read_text())
        and not declared_reason((MIGRATIONS / name).read_text())
    ]
    assert not undeclared, (
        "These migrations change stored system_config values of existing sites. Keep the "
        "site's choice (insert missing keys only), or add a line "
        "'-- system-config-value-change: <why every site must change>': " + ", ".join(undeclared)
    )


@pytest.mark.parametrize("name", [
    "20260819000006_enable_admin_owned_registration.sql",
    "20260820000002_add_admin_ui_feature_flags.sql",
])
def test_the_historical_overwrites_are_recognised(name):
    assert writes_config_values((MIGRATIONS / name).read_text())


@pytest.mark.parametrize("sql", [
    "INSERT INTO public.system_config (key, boolean_value) VALUES ('x', TRUE)\n"
    "ON CONFLICT (key) DO UPDATE SET boolean_value = EXCLUDED.boolean_value;",
    "INSERT INTO system_config(key,json_value,creation_spec) VALUES ('x','{}','a; b')\n"
    "ON CONFLICT (key) DO UPDATE SET creation_spec = EXCLUDED.creation_spec, json_value = EXCLUDED.json_value;",
    "INSERT INTO public.system_config (key, text_value) SELECT 'x', 'y'\n"
    "ON CONFLICT ON CONSTRAINT system_config_key_key DO UPDATE SET \"text_value\" = EXCLUDED.text_value;",
    "UPDATE public.system_config AS setting SET json_value = '{}' WHERE key = 'x';",
    "UPDATE system_config SET updated = now(), text_value='y' WHERE key='x';",
    "DO $m$ BEGIN UPDATE public.system_config SET int_value = 3 WHERE key = 'x'; END $m$;",
    "UPDATE public.system_config\nSET creation_spec = (\n    SELECT creation_spec FROM public.system_config\n"
    "    WHERE key = 'login_to_browse'\n), boolean_value = TRUE\nWHERE key = 'registration_enabled';",
    "INSERT INTO public.system_config (key, boolean_value) VALUES ('x', TRUE)\n"
    "ON CONFLICT (key) DO UPDATE SET creation_spec = (SELECT 'a' FROM pg_class WHERE false), "
    "boolean_value = EXCLUDED.boolean_value;",
    "UPDATE public.system_config SET (boolean_value, updated) = (TRUE, now()) WHERE key = 'x';",
    "DO $$ BEGIN\n    EXECUTE 'UPDATE public.system_config SET boolean_value = TRUE\n"
    "             WHERE key = ''registration_enabled''';\nEND $$;",
    "DO $$ BEGIN\n    EXECUTE format(\n        'UPDATE public.system_config '\n"
    "        'SET boolean_value = TRUE WHERE key = %L',\n        'registration_enabled'\n    );\nEND $$;",
    "DO $$ BEGIN EXECUTE 'UPDATE public.system_config ' || 'SET json_value = ''{}''::jsonb'; END $$;",
])
def test_value_writes_are_found(sql):
    assert writes_config_values(sql)


@pytest.mark.parametrize("sql", [
    "INSERT INTO public.system_config (key, boolean_value) VALUES ('x', FALSE)\n"
    "ON CONFLICT (key) DO NOTHING;",
    "INSERT INTO public.system_config (key, json_value) VALUES ('x', '{}')\n"
    "ON CONFLICT (key) DO UPDATE SET creation_spec = EXCLUDED.creation_spec, updated = now()\n"
    "WHERE public.system_config.json_value = EXCLUDED.json_value;",
    "UPDATE public.system_config SET creation_spec = 'json_value = 1; text_value = 2', value_type = 5 WHERE key = 'x';",
    "UPDATE public.system_config\nSET creation_spec = CASE WHEN boolean_value = TRUE\n"
    "    THEN 'enabled' ELSE 'disabled' END;",
    "UPDATE public.system_config SET creation_spec = coalesce(text_value, 'x') WHERE json_value IS NULL;",
    "-- UPDATE public.system_config SET json_value = '{}';\nSELECT 1;",
    "UPDATE public.system_config_history SET json_value = '{}';",
    "UPDATE public.other_table SET json_value = '{}' FROM public.system_config WHERE true;",
    "SELECT 'UPDATE public.system_config SET boolean_value = TRUE';",
])
def test_metadata_and_other_tables_are_not_value_writes(sql):
    assert not writes_config_values(sql)


def test_a_declaration_needs_a_reason():
    assert declared_reason("-- system-config-value-change: every site must fail closed after K12\n")
    assert declared_reason("-- system-config-value-change: yes\n") is None
    assert declared_reason("SELECT 1; -- system-config-value-change: trailing comments do not count\n") is None
