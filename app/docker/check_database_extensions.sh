#!/bin/sh
# Load both extensions in a disposable cluster using only a private Unix socket.
set -eu
cluster="$(mktemp -d)"
cleanup() {
    if [ -f "$cluster/postmaster.pid" ]; then
        gosu postgres pg_ctl -D "$cluster" -m immediate -w stop >/dev/null
    fi
    rm -rf -- "$cluster"
}
trap cleanup EXIT
chown postgres:postgres "$cluster"
gosu postgres initdb -D "$cluster" --no-locale --no-sync --auth-local=trust --auth-host=reject >/dev/null
gosu postgres pg_ctl -D "$cluster" -w \
    -o "-c listen_addresses= -c unix_socket_directories=$cluster" start >/dev/null
result="$(gosu postgres psql -XAtq -v ON_ERROR_STOP=1 -h "$cluster" -d postgres <<'SQL'
CREATE SCHEMA postgis;
CREATE EXTENSION postgis WITH SCHEMA postgis;
CREATE EXTENSION vector;
SELECT current_setting('server_version_num')::int BETWEEN 160016 AND 169999
   AND postgis.ST_SRID(postgis.ST_Transform(postgis.ST_SetSRID(postgis.ST_MakePoint(25, 60), 4326), 3857)) = 3857
   AND '[1,2]'::vector <-> '[1,2]'::vector = 0;
SQL
)"
test "$result" = t
