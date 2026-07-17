#!/bin/sh
# g22c — defeat Query's required-lower-bound guard.
#
# The regression: a previous build shipped a /picture endpoint with no limit cap. Here the
# "Limit > 0 is REQUIRED" guard is neutered, so Query{Limit: 0} (and negative limits, which become
# an UNBOUNDED `LIMIT -1` in sqlite) are accepted. The bound becomes advisory. Run from repo root.
set -eu
f=services/knowledge/store.go

before='if q.Limit <= 0 {'
if ! grep -qF "$before" "$f"; then
	echo "g22c-limit-unbounded: target '$before' not found in $f" >&2
	exit 1
fi

perl -0777 -i -pe 's/\tif q\.Limit <= 0 \{/\tif false { \/\/ MUTANT g22c-limit-unbounded/' "$f"

if grep -qF "$before" "$f"; then
	echo "g22c-limit-unbounded: mutation did not apply — guard still present" >&2
	exit 1
fi
if ! grep -q 'MUTANT g22c-limit-unbounded' "$f"; then
	echo "g22c-limit-unbounded: replacement marker missing" >&2
	exit 1
fi
