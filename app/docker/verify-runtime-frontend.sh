#!/bin/sh
# Checks the assembled browser files in the completed application image.
# Also runs against a local image or an exported runtime application directory.
# Refuses development test files in both core and feature frontend directories.
set -eu

cd "${1:?expected the runtime application directory}"
if [ ! -s frontend/index.html ]; then
    printf 'Missing runtime frontend/index.html in %s\n' "$PWD" >&2
    exit 1
fi

set -- ./frontend
for directory in ./components/*/frontend; do
    if [ -d "$directory" ]; then
        set -- "$@" "$directory"
    fi
done
test_file=$(find "$@" -name '*.test.js' ! -type d -print -quit)
if [ -n "$test_file" ]; then
    printf 'Runtime public frontend contains a test file: %s\n' "$test_file" >&2
    exit 1
fi
printf 'Runtime public frontend contains zero *.test.js files.\n'
