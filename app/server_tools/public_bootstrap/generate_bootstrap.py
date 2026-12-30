#!/usr/bin/env python3
"""generate_bootstrap.py
Assembles Filterest's reviewed public schema, synthetic seeds and hashes.
Connects public sources and migrations to reproducible fresh installations.
Keeps live databases, credentials and non-public source trees outside generation."""
from __future__ import annotations
import argparse
import re
import sys
import tempfile
from pathlib import Path
from sql_identifier_validator import validate_sql_identifiers
from timestamp_schema_validator import validate_zoned_timestamp_schema

public_root = Path(__file__).resolve().parents[3]
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--target", type=Path, default=public_root, help="Filterest root receiving app/server_tools/public_bootstrap.")
parser.add_argument("--app-version")
parser.add_argument("--db-version")
parser.add_argument("--check", action="store_true", help="Compare generated bootstrap artifacts without writing them.")
parser.add_argument("--snapshot", action="store_true", help="Also generate/check the selected DB schema snapshot.")
args = parser.parse_args()
app_version = args.app_version or (public_root / "app/VERSION_APP").read_text().strip()
db_version = args.db_version or (public_root / "app/VERSION_DB").read_text().strip()
for label, version in (("app", app_version), ("DB", db_version)):
    if re.fullmatch(r"[0-9]+[.][0-9]+[.][0-9]+(?:[-+][A-Za-z0-9.-]+)?", version) is None:
        parser.error(f"Invalid {label} version")
public_bootstrap_sources = Path(__file__).resolve().parent / "source"
public_migrations = public_root / "app/server_tools/migrations"
bootstrap_dir = args.target.resolve() / "app/server_tools/public_bootstrap"
for path in (bootstrap_dir.parent.parent, bootstrap_dir.parent, bootstrap_dir,
             *(bootstrap_dir / name for name in ("schema.sql", "seed_data.sql", "manifest.json"))):
    if path.is_symlink():
        parser.error("Bootstrap output cannot use a symlink")

schema_sources = ("base.schema.sql", "runtime.schema.sql", "db_9_7_0.schema.sql", "app_tables.schema.sql", "column_supported_views.schema.sql", "media_assets.schema.sql")
seed_sources = ("base.seed.sql", "runtime.seed.sql", "app_tables.seed.sql", "app_tables.lang_keys.sql", "db_9_7_0.seed.sql", "db_9_7_0.lang_keys.sql", "field_settings.lang_keys.sql", "label_value_layout.lang_keys.sql", "article_view.seed.sql", "column_supported_views.seed.sql", "media_library.lang_keys.sql", "image_picker.lang_keys.sql", "search_filter_fallback.lang_keys.sql", "article_editor.lang_keys.sql", "dataset_rights.seed.sql")
developer_workflow_schema_migrations = (
    "20260919000007_create_developer_ticket_schema.sql",
    "20260919000008_create_developer_workline_schema.sql",
)
developer_workflow_seed_migrations = (
    "20260919000009_seed_developer_workflow_metadata.sql",
)
# Interface copy an upgrade seeds is seeded for a new installation by the same
# file, after every language row the reviewed sources above provide, and in the
# order an upgrade runs them.
language_seed_migrations = (
    "20260919000005_seed_dataset_form_dimension_language_keys.sql",
    "20260922000001_seed_failure_notice_and_dataset_form_language_keys.sql",
    "20260922000004_seed_request_notice_and_interface_language_keys.sql",
    "20260922000005_seed_interface_language_keys_of_9_8_1.sql",
    "20260922000006_seed_dataset_creation_warning_language_key.sql",
    "20260922000007_seed_embedding_refresh_and_dataset_header_language_keys.sql",
    "20260929000001_seed_connect_two_fields_language_keys.sql",
    "20260929000005_seed_missing_media_check_language_keys.sql",
    "20261005000005_seed_row_actor_language_keys.sql",
    "20261005000013_seed_login_name_keys.sql",
    "20261005000022_seed_favorites_language_keys.sql",
    "20261005000033_seed_front_page_language_keys.sql",
    "20261005000036_seed_row_group_classification_language_keys.sql",
    "20261005000038_seed_row_group_window_language_keys.sql",
    "20261005000039_seed_row_group_panel_language_keys.sql",
    "20261005000051_seed_relation_reference_language_key.sql",
    "20261005000055_seed_setting_check_language_keys.sql",
    "20261005000060_seed_shell_boot_recovery_language_keys.sql",
    "20261005000075_seed_runtime_grant_refusal_language_keys.sql",
    "20261005000086_seed_front_page_hero_language_keys.sql",
    "20261007000001_seed_row_group_match_mode_language_keys.sql",
    "20261007000002_seed_multiselect_language_keys.sql",
    "20261009000001_seed_front_page_description_language_key.sql",
    "20261009000002_seed_admin_version_info_language_keys.sql",
    "20261009000041_seed_dataset_appearance_refusal_keys.sql",
    "20261009000052_seed_application_update_refusal_keys.sql",
    "20261009000062_seed_three_place_appearance_reload.sql",
    "20261009000071_seed_publication_language_keys.sql",
    "20261009000073_repair_publication_translations.sql",
    "20261009000074_seed_filterbar_style_language_key.sql",
    "20261009000076_seed_dataset_kind_language_keys.sql",
    "20261009000081_seed_runtime_grant_policy_wait_language_key.sql",
    "20261013000002_seed_card_and_filterbar_language_keys.sql",
    "20261014000001_seed_article_view_access_language_keys.sql",
    "20261015000001_seed_record_title_language_keys.sql",
    "20261015000003_seed_dataset_default_view_language_keys.sql",
    "20261015000004_seed_lang_key_archiving_paused_language_keys.sql",
    "20261015000005_seed_row_group_match_selector_language_keys.sql",
    "20261015000007_seed_client_error_notice_language_key.sql",
    "20261015000014_seed_redirect_notice_language_keys.sql",
    "20261015000015_seed_cancel_changes_language_key.sql",
    "20261015000018_seed_article_presentations_language_keys.sql",
    "20261015000021_seed_filterbar_display_and_clear_language_keys.sql",
    "20261022000301_seed_home_phone_search_language_keys.sql",
    "20261029000001_seed_hero_sort_language_keys.sql",
    "20261029000002_replace_legacy_finnish_sort_labels.sql",
    "20261105000986_seed_row_presentation_default_language_keys.sql",
    "20261119000175_seed_public_article_language_keys.sql",
    "20261121000175_seed_bar_surface_language_keys.sql",
    "20261207011100_replace_login_privacy_acceptance_with_link.sql",
    "20261207019401_seed_row_submission_language_keys.sql",
    "20261211012501_seed_row_ai_conversation_text.sql",
    "20261226000100_seed_filterbar_panel_language_keys.sql",
    "20261227000101_seed_sort_default_unset_language_keys.sql",
    "20261227000102_seed_sort_column_time_language_keys.sql",
)
# A setting an upgrade adds is added for a new installation by the same file, so
# the default is written once and an upgraded site and a new one start with the
# same policy. Each of these leaves an existing value alone, except the two run
# choices of the missing-media check, which its file moves to after-update only.
setting_seed_migrations = (
    "20260927000001_add_absolute_sign_in_limit.sql",
    "20260929000004_add_missing_media_check_setting.sql",
    "20261005000032_add_front_page_settings.sql",
    "20261005000085_add_front_page_show_blocks.sql",
    "20261009000077_retire_global_dataset_alias_catalogue.sql",
    "20261015000008_seed_table_cell_max_lines.sql",
    "20261029000100_add_home_top_bar_setting.sql",
    "20261030000346_add_category_filter_button_width_mode.sql",
    "20261105000001_add_app_log_search_terms.sql",
)
# What an upgrade adds where a site lacks it — a table, or a relationship between
# two tables — is added for a new installation by the same file, so an upgraded
# database and a newly installed one end with the same schema, stated once.
repair_schema_migrations = (
    "20260922000002_create_missing_deletion_log.sql",
    "20260926000001_restore_system_foreign_keys.sql",
    "20260926000003_create_revoked_sign_in_store.sql",
    "20261005000001_add_row_actor_support.sql",
    "20261005000002_key_row_actor_marks_by_table_uid.sql",
    "20261005000006_check_row_actor_trigger_definitions.sql",
    "20261005000011_separate_login_names.sql",
    "20261005000014_add_password_reset_dummy_work.sql",
    "20261005000021_create_system_favorites.sql",
    "20261005000030_create_front_page_revision_metadata.sql",
    "20261005000031_create_system_front_page_blocks.sql",
    "20261005000035_add_row_group_classifications.sql",
    "20261005000040_add_surviving_sign_in.sql",
    "20261005000070_drop_column_label_value_layout.sql",
    "20261009000003_create_system_dataset_appearance.sql",
    "20261009000020_add_migration_execution_evidence.sql",
    "20261009000040_cut_over_dataset_card_appearance.sql",
    "20261009000050_create_application_update_admission.sql",
    "20261009000060_extend_dataset_appearance_three_places.sql",
    "20261009000070_add_publication_fields_to_release_goals.sql",
    "20261009000075_add_dataset_kind_contracts.sql",
    "20261009000078_enforce_dataset_name_namespace.sql",
    "20261009000079_reconcile_system_database_identity_schema.sql",
    "20261009000080_zone_platform_managed_timestamps.sql",
    "20261015000010_add_article_bundle_storage.sql",
    "20261015000011_add_article_bundle_mutations.sql",
    "20261015000013_add_filterbar_preferences.sql",
    "20261015000016_seed_first_run_setup_code.sql",
    "20261015000017_add_article_presentations_editor.sql",
    "20261015000020_add_row_group_heading_order_appearance_field.sql",
    "20261024000001_add_saved_home_boxes.sql",
    "20261105000985_add_row_article_default_presentation.sql",
    "20261129001005_add_payment_receipt_access.sql",
    "20261129009370_keep_every_language_in_lang_key_archive.sql",
    "20261202001850_add_japanese_interface_language.sql",
    "20261207006800_allow_dataset_share_image.sql",
    "20261207009400_strict_administrator_rule.sql",
    "20261207010410_keep_row_updated_times.sql",
    "20261207011140_remove_row_group_memberships_of_deleted_rows.sql",
    "20261207011142_remove_access_rules_of_deleted_rows.sql",
    "20261207011145_bind_comments_and_chats_to_dataset_identity.sql",
    "20261207019400_create_row_submission_receipts.sql",
    "20261211012400_delete_comments_with_parent_rows.sql",
    "20261211012500_add_row_ai_conversations.sql",
)
# Complete the physical actor columns after development tables and support functions,
# before schema privileges. The data step later registers the same columns.
schema_completion_sources = ("row_actor_columns.schema.sql",)
# The development metadata seed describes every physical column with generic defaults,
# so the actor columns it meets get here the metadata an upgrade's data step gives them.
seed_completion_sources = ("row_actor_metadata.seed.sql",)
# Runs after every table exists, as the importing application role, so a new
# installation withholds table creation from PUBLIC exactly as an upgrade does.
schema_privilege_migrations = (
    "20260921000001_withdraw_public_table_creation.sql",
    "20261227000100_allow_unsetting_dataset_sort_defaults.sql",
)
# A release's data step is run for a new installation by the same file, after every
# seed: it needs the groups, folders, users and registry rows the seeds create. Each
# is one DO block that writes its own completion marker.
release_data_migrations = (
    "20261005000004_add_row_actor_columns.sql",
    "20261005000023_register_system_favorites.sql",
    "20261005000034_register_system_front_page_blocks.sql",
    "20261005000037_register_row_group_classifications.sql",
    "20261005000050_require_registry_reference_key.sql",
    "20261005000080_add_dataset_media_hidden.sql",
    "20261009000051_register_application_update_capability.sql",
    "20261009000061_backfill_dataset_appearance_three_places.sql",
    "20261009000072_register_publication_columns.sql",
    "20261009000082_complete_registered_column_metadata.sql",
    "20261009000083_add_automatic_log_retention.sql",
    "20261015000002_set_exceptional_record_headers.sql",
    "20261015000006_backfill_translation_object_sources.sql",
    "20261015000009_add_card_image_usage_presentation.sql",
    "20261015000012_materialize_article_bundles.sql",
    "20261106000100_move_disclosure_defaults_to_appearance.sql",
    "20261201001040_pin_function_lookup_paths.sql",
    # Explicit seed IDs must exist before a missing group allocator is floored.
    "20261210000001_complete_user_group_id_generation.sql",
    "20261219000100_card_heading_layout.sql",
    "20261223000100_card_heading_icon.sql",
    "20261225000100_card_links_clickable.sql",
    "20261226000101_shorten_filter_query_mode_label.sql",
)
# The record of each database release is not run by the bootstrap: the acceptance
# block below writes the version row of the version this bootstrap is built for.
release_record_migrations = (
    "20261005000099_record_database_release_9_10_0.sql",
    "20261007000099_record_database_release_9_10_1.sql",
    "20261009000099_record_database_release_9_11_0.sql",
    "20261013000099_record_database_release_9_11_1.sql",
    "20261014000099_record_database_release_9_11_2.sql",
    "20261015000099_record_database_release_9_12_0.sql",
    "20261022000399_record_database_release_9_13_0.sql",
    "20261024000099_record_database_release_9_13_1.sql",
    "20261029000099_record_database_release_9_13_2.sql",
    "20261029000199_record_database_release_9_13_3.sql",
    "20261030000399_record_database_release_category_button_width.sql",
    "20261105000099_record_database_release_app_log_search_terms.sql",
    "20261105000999_record_database_release_row_article_default.sql",
    "20261106000199_record_database_release_disclosure_defaults.sql",
    "20261119000199_record_database_release_public_articles.sql",
    "20261121000199_record_database_release_bar_surface.sql",
    "20261129001006_record_database_release_payment_receipt_access.sql",
    "20261129009371_record_database_release_lossless_lang_key_archive.sql",
    "20261201001041_record_database_release_function_lookup_paths.sql",
    "20261202001851_record_database_release_japanese_language.sql",
    "20261207006801_record_database_release_dataset_share_image.sql",
    "20261207009401_record_database_release_strict_administrator_rule.sql",
    "20261207010419_record_database_release_row_updated_times.sql",
    "20261207011199_record_database_release_privacy_retention.sql",
    "20261207019409_record_database_release_row_submission_receipts.sql",
    "20261210000009_record_database_release_user_group_ids.sql",
    "20261211012409_record_database_release_row_comment_cleanup.sql",
    "20261211012509_record_database_release_row_ai_conversations.sql",
    "20261219000109_record_database_release_card_heading_layout.sql",
    "20261223000109_record_database_release_card_heading_icon.sql",
    "20261225000109_record_database_release_card_links_clickable.sql",
    "20261226000109_record_database_release_filterbar_panel.sql",
    "20261227000109_record_database_release_sort_default_unset.sql",
)
# Every public migration whose sequence number comes after this one belongs to
# exactly one list above, so no file is marked as run while missing from the
# bootstrap. Older files predate the rule; 20260929000006 recorded DB 9.9.2.
classified_after_sequence = "20260929000006"
schema_phase_lists = (developer_workflow_schema_migrations, repair_schema_migrations, schema_privilege_migrations)
marker_required_lists = schema_phase_lists + (release_data_migrations,)
completion_marker_pattern = re.compile(r"^-- COMPLETION_MARKER:\s*(\S+)\s*$", re.MULTILINE)
final_check_pattern = re.compile(r"^-- FINAL_CHECK:\s*(\S+)\s*$", re.MULTILINE)

def reviewed_source(name: str) -> str:
    path = public_bootstrap_sources / name
    if path.is_symlink() or not path.is_file():
        parser.error(f"Reviewed public source missing or not regular: {name}")
    return path.read_text(encoding="utf-8")

def reviewed_public_migration(name: str) -> str:
    path = public_migrations / name
    if path.is_symlink() or not path.is_file():
        parser.error(f"Reviewed public migration missing or not regular: {name}")
    return path.read_text(encoding="utf-8")

# A namespace upgrade owns schema and refusal copy together. Its schema must be
# present before the registry seeds; translations need the seeded language rows.
# The exact full file still owns the baseline hash and completion marker.
# Schema migrations may also canonicalize data after historical backfills; keep
# that suffix before article materialization without editing released migration bytes.
language_phase_marker = "-- BOOTSTRAP_LANGUAGE_SEED\n"
after_data_phase_marker = "-- BOOTSTRAP_AFTER_DATA_SEED\n"

def schema_migration_parts(name: str) -> tuple[str, str, str]:
    text = reviewed_public_migration(name)
    if text.count(language_phase_marker) > 1 or text.count(after_data_phase_marker) > 1:
        parser.error(f"Migration repeats its bootstrap phase marker: {name}")
    text, data_separator, after_data = text.partition(after_data_phase_marker)
    before, separator, after = text.partition(language_phase_marker)
    return before, after if separator else "", after_data if data_separator else ""

# The runner commits each upgrade migration separately; a bootstrap may import
# the whole seed in one transaction. Drain only this batch's deferred events
# before data-step DDL (notably the released registry-key ALTER), then restore
# deferral for atomic bundle writes. Keep this in the generator: seed-only edits
# disappeared on regeneration after the rebase. Older-schema upgrade proofs have
# no article constraint yet, so the boundary is conditional on its presence.
article_bundle_seed_boundary = """
-- Drain article events before the next data migration without changing other constraints.
DO $article_bundle_seed_boundary$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
               WHERE conrelid = 'public.system_db_tables'::regclass
                 AND conname = 'article_bundle_invariant') THEN
        SET CONSTRAINTS public.article_bundle_invariant IMMEDIATE;
        SET CONSTRAINTS public.article_bundle_invariant DEFERRED;
    END IF;
END $article_bundle_seed_boundary$;
"""

# Folded schema metadata needs the earlier registry/backfills, but must not queue
# covered writes after article materialization's final check and completion marker.
# Drain it at that boundary, then let materialization include every seeded field.
# Upgrades still execute each complete migration in filename order/its own transaction.
article_seed_index = release_data_migrations.index("20261015000012_materialize_article_bundles.sql")
release_seed_before_article = "".join(article_bundle_seed_boundary + reviewed_public_migration(name)
                                     for name in release_data_migrations[:article_seed_index])
release_seed_from_article = "".join(article_bundle_seed_boundary + reviewed_public_migration(name)
                                   for name in release_data_migrations[article_seed_index:])

schema_sql = (
    "".join(reviewed_source(name) for name in schema_sources)
    + "".join(reviewed_public_migration(name) for name in developer_workflow_schema_migrations)
    + "".join(schema_migration_parts(name)[0] for name in repair_schema_migrations)
    + "".join(reviewed_source(name) for name in schema_completion_sources)
    + "".join(reviewed_public_migration(name) for name in schema_privilege_migrations)
)
seed_sql = (
    "".join(reviewed_source(name) for name in seed_sources)
    + "".join(reviewed_public_migration(name) for name in developer_workflow_seed_migrations)
    + "".join(reviewed_source(name) for name in seed_completion_sources)
    + "".join(reviewed_public_migration(name) for name in language_seed_migrations)
    + "".join(schema_migration_parts(name)[1] for name in repair_schema_migrations)
    + "".join(reviewed_public_migration(name) for name in setting_seed_migrations)
    + release_seed_before_article
    + "".join(schema_migration_parts(name)[2] for name in repair_schema_migrations)
    + release_seed_from_article
)
if "__FILTEREST_DB_VERSION__" in schema_sql + seed_sql:
    parser.error("The version row belongs to the acceptance block, not to a source")

# Every file the bootstrap marks as run is in it, and every file that must prove it
# ran to the end says how: schema-phase and data files name a completion marker, and
# a file may name a final check, which the acceptance block runs after the import.
included_migrations = [
    name
    for names in (developer_workflow_schema_migrations, repair_schema_migrations, schema_privilege_migrations,
                  developer_workflow_seed_migrations, language_seed_migrations, setting_seed_migrations,
                  release_data_migrations)
    for name in names
]
classified = included_migrations + list(release_record_migrations)
for name in sorted({name for name in classified if classified.count(name) > 1}):
    parser.error(f"Migration listed in more than one bootstrap class: {name}")
for name in release_record_migrations:
    if "_record_database_release_" not in name:
        parser.error(f"Only release records may stay out of the bootstrap: {name}")
for path in sorted(public_migrations.glob("*.sql")):
    if "'" in path.name or "/" in path.name:
        parser.error(f"public migration filename is not safe for the bootstrap ledger: {path.name}")
    if path.name[:14] > classified_after_sequence and path.name not in classified:
        parser.error(f"Migration is in no bootstrap class: {path.name}")
    if path.name[:14] > classified_after_sequence:
        try:
            validate_sql_identifiers(path.read_text(encoding="utf-8"), path.name)
        except ValueError as error:
            parser.error(str(error))
completion_markers: list[str] = []
final_checks: list[str] = []
for name in included_migrations:
    text = reviewed_public_migration(name)
    markers = completion_marker_pattern.findall(text)
    checks = final_check_pattern.findall(text)
    if len(markers) > 1 or len(checks) > 1:
        parser.error(f"Migration declares more than one completion marker or final check: {name}")
    if not markers and name[:14] > classified_after_sequence and any(name in names for names in marker_required_lists):
        parser.error(f"Schema-phase or data migration declares no completion marker: {name}")
    for marker in markers:
        if re.fullmatch(r"[a-z0-9_]+", marker) is None or marker in completion_markers:
            parser.error(f"Completion marker is malformed or not unique: {marker} ({name})")
        completion_markers.append(marker)
    for check in checks:
        function = re.fullmatch(r"([a-z_][a-z0-9_]*)\.([a-z_][a-z0-9_]*)\(\)", check)
        if function is None:
            parser.error(f"Final check must name a schema-qualified function without arguments: {check} ({name})")
        created = re.compile(
            rf"\bCREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+{function.group(1)}\.{function.group(2)}\s*\(",
            re.IGNORECASE,
        )
        if created.search(schema_sql + seed_sql) is None:
            parser.error(f"Final check {check} is not created by this bootstrap ({name})")
        if check not in final_checks:
            final_checks.append(check)

# Enforce the same explicit content boundary used by the public release audit.
for label, sql in (("schema", schema_sql), ("seed", seed_sql)):
    try:
        validate_sql_identifiers(sql, f"bootstrap {label}")
        if label == "schema":
            validate_zoned_timestamp_schema(sql, "bootstrap schema")
    except ValueError as error:
        parser.error(str(error))
sys.path.insert(0, str(public_root / "app/server_tools/public_slice_export"))
from audit_public_bootstrap import ALLOWED_SCHEMA_TABLES, ALLOWED_SEED_TABLES, FORBIDDEN_CONTENT_PATTERNS, forbidden_content_match, TABLE_PATTERN, INSERT_TABLE_PATTERN, EMAIL_PATTERN
for label, sql, pattern, allowed in (
    ("schema", schema_sql, TABLE_PATTERN, ALLOWED_SCHEMA_TABLES),
    ("seed", seed_sql, INSERT_TABLE_PATTERN, ALLOWED_SEED_TABLES),
):
    forbidden_tables = {match.group(1).lower() for match in pattern.finditer(sql)} - allowed
    if forbidden_tables:
        parser.error(f"Unreviewed {label} tables: {sorted(forbidden_tables)}")
    for description, forbidden in FORBIDDEN_CONTENT_PATTERNS.items():
        if forbidden_content_match(sql, description, forbidden, public_root):
            parser.error(f"Public {label} contains forbidden {description}")
for address in EMAIL_PATTERN.findall(seed_sql):
    if not address.endswith((".invalid", "@example.com", "@example.org", "@example.net")):
        parser.error("Public seed contains an unreviewed email address")
output_bootstrap_dir = bootstrap_dir
output_bootstrap_dir.mkdir(parents=True, exist_ok=True)
staging = tempfile.TemporaryDirectory(prefix=".filterest-bootstrap-", dir=output_bootstrap_dir.parent)
bootstrap_dir = Path(staging.name)
(bootstrap_dir / "schema.sql").write_text(schema_sql, encoding="utf-8")
(bootstrap_dir / "seed_data.sql").write_text(seed_sql, encoding="utf-8")


import hashlib
import json
import os
import re
from collections import Counter
from pathlib import Path

repo_root = public_root




table_pattern = re.compile(
    r"\b(?:CREATE\s+TABLE(?:\s+IF\s+NOT\s+EXISTS)?|INSERT\s+INTO|COPY)\s+"
    r"((?:public|restricted)\.[A-Za-z0-9_]+)",
    re.IGNORECASE,
)
insert_table_pattern = re.compile(
    r"\bINSERT\s+INTO\s+((?:public|restricted)\.[A-Za-z0-9_]+)", re.IGNORECASE
)


def sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def split_sql_statements(sql: str) -> list[str]:
    statements: list[str] = []
    current: list[str] = []
    in_single_quote = False
    index = 0
    while index < len(sql):
        # A line comment is not SQL: an apostrophe in it must not open a string.
        if not in_single_quote and sql.startswith("--", index):
            newline = sql.find("\n", index)
            index = len(sql) if newline == -1 else newline
            continue
        char = sql[index]
        current.append(char)
        if char == "'":
            if index + 1 < len(sql) and sql[index + 1] == "'":
                current.append(sql[index + 1])
                index += 2
                continue
            in_single_quote = not in_single_quote
        elif char == ";" and not in_single_quote:
            statements.append("".join(current))
            current = []
        index += 1
    if "".join(current).strip():
        statements.append("".join(current))
    return statements


def count_insert_rows(seed_sql: str) -> dict[str, int]:
    counts: Counter[str] = Counter()
    tuple_pattern = re.compile(r"(?im)(?:^\s*|,\s*|\bVALUES\s*)\(")
    insert_column_list_pattern = re.compile(
        r"(\bINSERT\s+INTO\s+(?:public|restricted)\.[A-Za-z0-9_]+)\s*\([^)]*\)",
        re.IGNORECASE | re.DOTALL,
    )
    for statement in split_sql_statements(seed_sql):
        match = insert_table_pattern.search(statement)
        if not match:
            continue
        table = match.group(1).lower()
        countable_statement = insert_column_list_pattern.sub(r"\1", statement, count=1)
        counts[table] += len(tuple_pattern.findall(countable_statement))
    return dict(sorted(counts.items()))


schema_file = bootstrap_dir / "schema.sql"
seed_file = bootstrap_dir / "seed_data.sql"
migration_ledger_baseline = sorted(path.name for path in public_migrations.glob("*.sql"))
if not migration_ledger_baseline:
    raise SystemExit("public migration ledger baseline cannot be empty")
if any("'" in filename or "/" in filename for filename in migration_ledger_baseline):
    raise SystemExit("public migration filename is not safe for the bootstrap ledger")
def sql_text_array(values: list[str]) -> str:
    return "ARRAY[" + ", ".join(f"'{value}'" for value in values) + "]::text[]"


# The acceptance block is the seed's last statement and one statement, so the import
# is accepted whole or not at all: every included file's completion marker must be
# present and every declared final check must come back empty before the migration
# ledger and the version row are written. Every import path stops at the first
# error, so a failed check leaves no ledger and no version behind.
acceptance_lines = [
    "",
    "-- Generated migration-ledger baseline and version row, written by this acceptance block only after",
    "-- every completion marker is present and every final check comes back empty. These migrations are",
    "-- already embodied by this bootstrap. Hashes identify folded-in sources, not executed SQL.",
    "DO $filterest_acceptance$",
    "DECLARE",
    "    missing_markers text;",
    "    findings text;",
    "BEGIN",
]
if completion_markers:
    acceptance_lines += [
        "    SELECT string_agg(marker, ', ' ORDER BY marker) INTO missing_markers",
        f"      FROM unnest({sql_text_array(completion_markers)}) AS marker",
        "     WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records AS record",
        "                        WHERE record.migration = marker AND record.action = 'completed');",
        "    IF missing_markers IS NOT NULL THEN",
        "        RAISE EXCEPTION 'bootstrap import is incomplete; missing completion markers: %', missing_markers;",
        "    END IF;",
    ]
if final_checks:
    acceptance_lines += [
        "    SELECT string_agg(finding, '; ') INTO findings FROM (",
        "\n        UNION ALL\n".join(
            f"        SELECT '{check}: ' || result FROM {check} AS result" for check in final_checks
        ),
        "    ) AS checks (finding);",
        "    IF findings IS NOT NULL THEN",
        "        RAISE EXCEPTION 'bootstrap import failed its final checks: %', findings;",
        "    END IF;",
    ]
acceptance_lines += [
    "    INSERT INTO public.system_schema_migrations (filename, content_sha256, outcome, provenance) VALUES",
    ",\n".join(f"      ('{filename}', '{sha256(public_migrations / filename)}', 'bootstrap_baseline', 'bootstrap')"
                for filename in migration_ledger_baseline),
    "    ON CONFLICT (filename) DO NOTHING;",
    "    INSERT INTO public.system_db_version (version, description)",
    f"    VALUES ('{db_version}', 'Filterest generated public bootstrap');",
    "END",
    "$filterest_acceptance$;",
    "",
]
with seed_file.open("a", encoding="utf-8") as seed_handle:
    seed_handle.write("\n".join(acceptance_lines))
schema_sql = schema_file.read_text(encoding="utf-8", errors="replace")
seed_sql = seed_file.read_text(encoding="utf-8", errors="replace")

source_files = [
    public_bootstrap_sources / "base.schema.sql",
    public_bootstrap_sources / "base.seed.sql",
    public_bootstrap_sources / "field_settings.lang_keys.sql",
    public_bootstrap_sources / "label_value_layout.lang_keys.sql",
    Path(__file__).resolve(),
    Path(__file__).resolve().with_name("sql_identifier_validator.py"),
    Path(__file__).resolve().with_name("timestamp_schema_validator.py"),
    public_root / "app/server_tools/public_slice_export/audit_public_bootstrap.py",
    public_root / "app/server_tools/public_slice_export/public_bootstrap_table_allowlists.py",
    public_root / "app/server_tools/public_slice_export/public_bootstrap_policy.py",
    public_bootstrap_sources / "runtime.schema.sql",
    public_bootstrap_sources / "runtime.seed.sql",
    public_bootstrap_sources / "db_9_7_0.schema.sql",
    public_bootstrap_sources / "db_9_7_0.seed.sql",
    public_bootstrap_sources / "db_9_7_0.lang_keys.sql",
    public_bootstrap_sources / "app_tables.schema.sql",
    public_bootstrap_sources / "app_tables.seed.sql",
    public_bootstrap_sources / "app_tables.lang_keys.sql",
    public_bootstrap_sources / "article_view.seed.sql",
    public_bootstrap_sources / "media_assets.schema.sql",
    public_bootstrap_sources / "media_library.lang_keys.sql",
    public_bootstrap_sources / "column_supported_views.schema.sql",
    public_bootstrap_sources / "column_supported_views.seed.sql",
    public_bootstrap_sources / "image_picker.lang_keys.sql",
    public_bootstrap_sources / "search_filter_fallback.lang_keys.sql",
    public_bootstrap_sources / "article_editor.lang_keys.sql",
    public_bootstrap_sources / "dataset_rights.seed.sql",
    public_bootstrap_sources / "fixtures/runtime_media.v1.json",
]
source_files.extend(public_bootstrap_sources / name for name in schema_completion_sources + seed_completion_sources)
source_files.extend(sorted(public_migrations.glob("*.sql")))
source_files.extend(sorted((public_bootstrap_sources / "fixtures/icons").glob("*.svg")))
source_files.extend(sorted((public_bootstrap_sources / "fixtures/docs").glob("*.png")))
source_files.extend(sorted((public_bootstrap_sources / "fixtures/starter-images").glob("*.jpg")))

manifest = {
    "artifact": "filterest-public-bootstrap",
    "format_version": 2,
    "app_version": app_version,
    "db_version": db_version,
    "schema_source": "app/server_tools/public_bootstrap/source/base.schema.sql",
    "seed_source": "app/server_tools/public_bootstrap/source/base.seed.sql",
    "purpose": "local independent Filterest bootstrap without private source runtime dependency",
    "migration_ledger_baseline": migration_ledger_baseline,
    "allowed_schema_tables": sorted({match.group(1).lower() for match in table_pattern.finditer(schema_sql)}),
    "allowed_seed_tables": sorted({match.group(1).lower() for match in insert_table_pattern.finditer(seed_sql)}),
    "seed_row_counts": count_insert_rows(seed_sql),
    "generated_files": {
        "server_tools/public_bootstrap/schema.sql": {"sha256": sha256(schema_file)},
        "server_tools/public_bootstrap/seed_data.sql": {"sha256": sha256(seed_file)},
    },
    "source_files": {
        "filterest/" + path.relative_to(repo_root).as_posix(): {"sha256": sha256(path)}
        for path in source_files
    },
}

(bootstrap_dir / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
# Publish only after every input, ledger entry and generated hash was validated.
# A failed rebuild therefore leaves the previously usable package untouched.
outputs = [(bootstrap_dir / filename, output_bootstrap_dir / filename)
           for filename in ("schema.sql", "seed_data.sql", "manifest.json")]
if args.snapshot:
    outputs.append((schema_file, args.target.resolve() / "app/server_tools/versioning/schema_snapshots" / f"db-{db_version}.sql"))
if args.check:
    differences = [str(target) for source, target in outputs
                   if not target.is_file() or source.read_bytes() != target.read_bytes()]
    if differences:
        parser.error("Generated artifacts differ: " + ", ".join(differences))
else:
    # Copy, because the schema can also be the snapshot's source.
    for source, target in outputs:
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(source.read_bytes())
staging.cleanup()
print(f"{'Checked' if args.check else 'Generated'} public Filterest bootstrap: {output_bootstrap_dir}")
