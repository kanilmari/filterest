#!/usr/bin/env bash
# public_bootstrap.sh
# Normalizes the public schema stream for a local PostgreSQL installation, and
# imports a bootstrap package so that the first failed statement stops it.
# Bridges Filterest's portable bootstrap files and hosts with or without PostGIS.
# Exists so public installation never depends on Easelect's private backup archives,
# and so every import path follows one stop rule instead of its own.

# The public fixture lists two optional tables even when this installation
# has neither. Keep the decision inside the importing session, after schema
# creation and before the seed derives permissions from the catalogue.
stream_public_catalogue_seed() {
    cat <<'SQL' || return 1
SELECT to_regclass('public.spatial_ref_sys') IS NOT NULL AS seed_has_spatial,
       to_regclass('public.payments') IS NOT NULL AS seed_has_payments
\gset
SQL
    awk '
        /^\\(un)?restrict/ { next }
        /^INSERT INTO public\.system_db_tables$/ { catalogue=1 }
        catalogue && /^  \(209, \047spatial_ref_sys\047, .* 209, NULL, .* \047public\047, .*\),$/ {
            spatial++; print "\\if :seed_has_spatial"; print; print "\\endif"; next
        }
        catalogue && /^  \(216, \047payments\047, .* 216, NULL, .* \047public\047, .*\),$/ {
            payments++; print "\\if :seed_has_payments"; print; print "\\endif"; next
        }
        /;$/ { catalogue=0 }
        { print }
        END {
            if (spatial != 1 || payments != 1) {
                print "Unexpected public catalogue seed format" > "/dev/stderr"
                exit 1
            }
        }
    ' "$1"
}

# Stream a bootstrap schema in the form supported by the local cluster.
stream_bootstrap_schema_sql() {
    local schema_file="$1"
    local postgis_available="${2:-1}"

    if [[ "$postgis_available" == "1" ]]; then
        sed \
            -e 's/^CREATE SCHEMA postgis;$/CREATE SCHEMA IF NOT EXISTS postgis;/' \
            -e '/^\\restrict/d' \
            -e '/^\\unrestrict/d' \
            "$schema_file"
        return
    fi

    sed \
        -e 's/postgis\.geometry(Point,4326)/text/g' \
        -e '/^CREATE EXTENSION IF NOT EXISTS postgis WITH SCHEMA postgis;$/d' \
        -e '/^CREATE EXTENSION IF NOT EXISTS postgis;$/d' \
        -e '/^COMMENT ON EXTENSION postgis IS /d' \
        -e '/^\\restrict/d' \
        -e '/^\\unrestrict/d' \
        "$schema_file"
}

# Print the first error lines psql wrote, indented, for an import that failed.
bootstrap_import_first_errors() {
    local log_file="$1"
    if grep -qE "^(ERROR|psql:)" "$log_file"; then
        grep -E "^(ERROR|psql:)" "$log_file" | head -10 | sed 's/^/   /'
    else
        sed -n '1,10p' "$log_file" | sed 's/^/   /'
    fi
}

# Import a bootstrap package: its schema, then its seed, through one psql command,
# with ON_ERROR_STOP so the first failed statement of either file ends the import.
# A skipped schema error would leave the database looking installed while missing
# what the failed statement made; the seed's acceptance block then writes the
# migration ledger and version only after every completion marker and final check.
# Prints the first errors and returns non-zero on failure; the caller must not
# start the application then.
# Usage: import_bootstrap_package <schema.sql> <seed_data.sql> <postgis_available 0|1> <psql command...>
import_bootstrap_package() {
    local schema_file="$1"
    local seed_file="$2"
    local postgis_available="$3"
    shift 3
    local log_file=""
    local file=""

    for file in "$schema_file" "$seed_file"; do
        if [[ ! -f "$file" ]]; then
            echo "Bootstrap import failed: ${file} is missing." >&2
            return 1
        fi
    done
    # Validate the small, public seed before psql can apply even the schema.
    # Send those same bytes so a second read cannot change the validated rows.
    local catalogue_seed=""
    if [[ "${DUMP_SOURCE_KIND:-}" == public_plain_seed &&
          "$seed_file" == "${FILTEREST_SOURCE_ROOT:-}/server_tools/public_bootstrap/seed_data.sql" ]]; then
        catalogue_seed="$(stream_public_catalogue_seed "$seed_file")" || return 1
    fi
    if [[ -n "${FILTEREST_RECOVERY_CONTENT_ROOT:-}" ]]; then
        log_file="$(filterest_recovery_mktemp "$FILTEREST_RECOVERY_CONTENT_ROOT")" || return 1
    else
        log_file="$(mktemp)" || return 1
    fi
    # One session holds the exclusive barrier through both schema and seed.
    # Callers keep applications/workers stopped until this import and the next
    # start-up reconciliation succeed. A separate psql per file loses the lock.
    if ! (
        set -o pipefail
        {
            printf "SELECT pg_advisory_lock(hashtext('filterest.runtime_startup_barrier'));\n"
            stream_bootstrap_schema_sql "$schema_file" "$postgis_available" || exit 1
            if [[ -n "$catalogue_seed" ]]; then
                printf '%s\n' "$catalogue_seed" || exit 1
            else
                sed -e '/^\\restrict/d' -e '/^\\unrestrict/d' "$seed_file" || exit 1
            fi
        } | _bootstrap_import_diagnostics "$log_file" "$@" -v ON_ERROR_STOP=1
    ); then
        echo "Bootstrap package import failed; first errors:" >&2
        bootstrap_import_first_errors "$log_file" >&2
        rm -f "$log_file"
        return 1
    fi
    rm -f "$log_file"
}

_bootstrap_import_diagnostics() {
    local log_file="$1"
    shift
    if [[ -n "${FILTEREST_RECOVERY_CONTENT_ROOT:-}" ]]; then
        filterest_recovery_to_file "$FILTEREST_RECOVERY_CONTENT_ROOT" "$log_file" _bootstrap_merged_diagnostics "$@"
    else
        "$@" >"$log_file" 2>&1
    fi
}

_bootstrap_merged_diagnostics() { "$@" 2>&1; }
