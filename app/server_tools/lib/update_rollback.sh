# update_rollback.sh
# Restores the previous Filterest release after a failed update.
# Bridges the updater, the authenticated backup packet and native/Docker start.
# Exists so a failed update returns to the old commit and database before reopening.

# What: records the migration ledger from the profile's real database.
# Between what: the live database before apply_update and the same query after a failure.
# Why: a bare host psql can read the wrong database and skip a needed restore.
capture_migration_ledger() {
    local destination="$1"
    local recovery_profile=native
    local settings=()
    if [[ "$PROFILE" == docker ]]; then
        recovery_profile=docker
    else
        settings=(--settings "$EASELECT_DEV_ENV_FILE" --settings "$EASELECT_RUNTIME_ENV_FILE")
    fi
    filterest_recovery_python "$INSTALLATION_ROOT" python3 - \
        "$destination" "$INSTALLATION_ROOT" "$SOURCE_ROOT" "$recovery_profile" \
        ${settings[@]+"${settings[@]}"} <<'PY'
import hashlib, sys
from pathlib import Path
destination, root, source_root, profile = sys.argv[1:5]
settings = [Path(value) for value in sys.argv[5:] if value != "--settings"]
sys.path.insert(0, str(Path(source_root) / "server_tools" / "lib"))
import database_recovery as recovery
sql = (
    "SELECT filename || '|' || COALESCE(content_sha256,'') || '|' || "
    "COALESCE(outcome,'') || '|' || COALESCE(provenance,'') "
    "FROM public.system_schema_migrations ORDER BY filename"
)
try:
    paths = recovery.setting_paths(Path(root), profile, settings)
    logs = Path(destination).parent
    database = recovery.Database(Path(root), profile, paths, logs)
    text = database.sql(sql, database=database.name)
except Exception:
    Path(destination).write_text("unavailable\n", encoding="utf-8")
    raise SystemExit(0)
digest = hashlib.sha256(text.encode()).hexdigest()
Path(destination).write_text(digest + "\n", encoding="utf-8")
PY
}

ledger_unchanged() {
    local before="$1" after=""
    [[ -f "$before" ]] || return 1
    after="$(mktemp "${TMPDIR:-/tmp}/filterest-ledger.XXXXXX")"
    capture_migration_ledger "$after"
    if [[ "$(cat -- "$before")" == "unavailable" || "$(cat -- "$after")" == "unavailable" ]]; then
        rm -f -- "$after"
        return 1
    fi
    if cmp -s -- "$before" "$after"; then
        rm -f -- "$after"
        return 0
    fi
    rm -f -- "$after"
    return 1
}

# What: returns the installation to the previous release after a failed update.
# Between what: a held update backup and the old application process.
# Why: a start, apply, migration or readiness failure must not leave the new
# checkout serving a partly migrated database.
rollback_failed_update() {
    local backup_dir="${1:-$BACKUP_DIR}"
    local previous_commit="" previous_version="" reason="${2:-the update failed}"
    local restore_database=1
    ROLLBACK_IN_PROGRESS=1
    filterest_recovery_diagnostic "$INSTALLATION_ROOT" 'Rolling back the failed update: %s\n' "$reason"
    [[ -d "$backup_dir" && ! -L "$backup_dir" ]] || die "rollback requires the update backup folder"
    if [[ "${ROLLBACK_OPERATOR:-0}" -eq 1 ]]; then
        [[ -f "$backup_dir/update.backup.json" && ! -L "$backup_dir/update.backup.json" ]] || \
            die "rollback-update requires a completed update backup"
    fi

    if [[ "$PROFILE" == "docker" ]]; then
        docker_runner stop-app || true
    elif [[ "$PROFILE" == "admin" ]]; then
        filterest_recovery_output "$INSTALLATION_ROOT" "$SOURCE_ROOT/server_tools/run_filterest_admin.sh" stop || true
    else
        filterest_recovery_output "$INSTALLATION_ROOT" "$INSTALLATION_ROOT/ctl" --stop || true
    fi

    if [[ -f "$backup_dir/update.backup.json" ]]; then
        previous_commit="$(
            if [[ "$PROFILE" == docker ]]; then
                filterest_recovery_python "$INSTALLATION_ROOT" python3 "$SOURCE_ROOT/server_tools/lib/database_recovery_update.py" verify \
                    --root "$INSTALLATION_ROOT" --profile docker --backup "$backup_dir" --print-source-commit
            else
                filterest_recovery_python "$INSTALLATION_ROOT" python3 "$SOURCE_ROOT/server_tools/lib/database_recovery_update.py" verify \
                    --root "$INSTALLATION_ROOT" --profile native \
                    --settings "$EASELECT_DEV_ENV_FILE" --settings "$EASELECT_RUNTIME_ENV_FILE" \
                    --backup "$backup_dir" --print-source-commit
            fi
        )" || die "rollback could not read the previous source commit from the update backup"
        previous_commit="${previous_commit##*$'\n'}"
        [[ "$previous_commit" =~ ^[0-9a-f]{40}([0-9a-f]{24})?$ ]] || die "rollback refused an unauthenticated previous source commit"

        filterest_recovery_output "$INSTALLATION_ROOT" git -C "$INSTALLATION_ROOT" reset --hard "$previous_commit" || \
            die "rollback could not reset the checkout to the previous release"
    else
        restore_database=0
        previous_commit="$(filterest_recovery_utility "$INSTALLATION_ROOT" git -C "$INSTALLATION_ROOT" rev-parse HEAD)"
        filterest_recovery_diagnostic "$INSTALLATION_ROOT" 'Update backup is incomplete; checkout and database stay at the previous release.\n'
    fi

    if [[ "$restore_database" -eq 1 && -n "${LEDGER_SNAPSHOT:-}" ]] && ledger_unchanged "$LEDGER_SNAPSHOT"; then
        restore_database=0
        filterest_recovery_diagnostic "$INSTALLATION_ROOT" 'Migration ledger unchanged; database restore skipped.\n'
    fi
    if [[ "$restore_database" -eq 1 ]]; then
        if [[ "$PROFILE" == docker ]]; then
            docker_runner restore-database --backup "$backup_dir" --yes || die "rollback could not restore the database"
        else
            filterest_recovery_python "$INSTALLATION_ROOT" python3 "$SOURCE_ROOT/server_tools/lib/database_recovery.py" restore \
                --root "$INSTALLATION_ROOT" --profile native \
                --settings "$EASELECT_DEV_ENV_FILE" --settings "$EASELECT_RUNTIME_ENV_FILE" \
                --backup "$backup_dir" --yes || die "rollback could not restore the database"
        fi
    fi

    previous_version="$(filterest_recovery_version "$INSTALLATION_ROOT" "$APP_VERSION_FILE")"
    if [[ "$PROFILE" != docker ]]; then
        FILTEREST_RECOVERY_CONTENT_ROOT="$INSTALLATION_ROOT" \
            filterest_recovery_output "$INSTALLATION_ROOT" "$SOURCE_ROOT/server_tools/install_filterest.sh" --profile "$PROFILE" --yes --no-start || \
            die "rollback could not reinstall the previous native release"
    fi

    if [[ "$PROFILE" == docker ]]; then
        ENABLE_SQL_MIGRATIONS=false EASELECT_MIGRATION_FILE_ALLOWLIST="" \
            docker_runner start --for-update 9>&- || die "rollback could not start the previous Docker release"
        local ready_options=()
        [[ -n "${READY_TIMEOUT:-}" ]] && ready_options=(--timeout "$READY_TIMEOUT")
        docker_runner ready-check --expect-version "$previous_version" ${ready_options[@]+"${ready_options[@]}"} || \
            die "rollback started the previous release but it did not report ready"
    elif [[ "$PROFILE" == admin ]]; then
        ENABLE_SQL_MIGRATIONS=false EASELECT_MIGRATION_FILE_ALLOWLIST="" \
            filterest_recovery_output "$INSTALLATION_ROOT" "$SOURCE_ROOT/server_tools/run_filterest_admin.sh" start 9>&- || \
            die "rollback could not start the previous native release"
        native_ready_check "$previous_version" || die "rollback started the previous release but it did not report ready"
    else
        local port=""
        port="$(environment_value APP_PORT)"
        [[ -n "$port" ]] || port="$(filterest_native_default_port "$INSTALLATION_ROOT")"
        ENABLE_SQL_MIGRATIONS=false EASELECT_MIGRATION_FILE_ALLOWLIST="" \
            filterest_recovery_output "$INSTALLATION_ROOT" "$INSTALLATION_ROOT/ctl" -p "$port" 9>&- || \
            die "rollback could not start the previous native release"
        native_ready_check "$previous_version" || die "rollback started the previous release but it did not report ready"
    fi

    if [[ "${ROLLBACK_OPERATOR:-0}" -eq 1 ]]; then
        filterest_recovery_diagnostic "$INSTALLATION_ROOT" 'Filterest rolled back to version %s at commit %s. The update backup remains in %s.\n' \
            "$previous_version" "$previous_commit" "$backup_dir"
        return 0
    fi
    die "Filterest rolled back to version $previous_version at commit $previous_commit after $reason. The update backup remains in $backup_dir."
}

native_ready_check() {
    local expected="$1" port="" body="" timeout="${READY_TIMEOUT:-60}"
    local deadline=0
    port="$(environment_value APP_PORT)"
    [[ -n "$port" ]] || port="$(filterest_native_default_port "$INSTALLATION_ROOT")"
    deadline=$((SECONDS + timeout))
    while (( SECONDS < deadline )); do
        if body="$(filterest_recovery_utility "$INSTALLATION_ROOT" curl --silent --show-error --insecure \
            --connect-timeout 5 --max-time 10 \
            "https://localhost:${port}/system/ready")"; then
            compact="${body//[[:space:]]/}"
            if [[ "$compact" == *'"ready":true'* && ( "$body" == *"\"app_version\":\"$expected\""* || "$body" == *"\"app_version\": \"$expected\""* ) ]]; then
                return 0
            fi
        fi
        sleep 1
    done
    return 1
}
