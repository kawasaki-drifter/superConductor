#!/bin/sh
# g22c — defeat the MaxLimit cap.
#
# The cap must be enforced, not advisory. This neuters the upper-bound check so Query{Limit:
# MaxLimit+1} is accepted — a caller (or a bug upstream) can name any window size it likes and the
# store obeys. Run from the repo root.
set -eu
f=services/knowledge/store.go

before='if q.Limit > MaxLimit {'
if ! grep -qF "$before" "$f"; then
	echo "g22c-cap-bypass: target '$before' not found in $f" >&2
	exit 1
fi

perl -0777 -i -pe 's/\tif q\.Limit > MaxLimit \{/\tif false { \/\/ MUTANT g22c-cap-bypass/' "$f"

if grep -qF "$before" "$f"; then
	echo "g22c-cap-bypass: mutation did not apply — cap check still present" >&2
	exit 1
fi
if ! grep -q 'MUTANT g22c-cap-bypass' "$f"; then
	echo "g22c-cap-bypass: replacement marker missing" >&2
	exit 1
fi
