#!/bin/sh
# g22c — defeat Retrieve's required-lower-bound guard.
#
# Retrieve is bounded on the same principle as Query: TopK is REQUIRED, > 0. This neuters the
# guard so Retrieve{TopK: 0} is accepted. Run from the repo root.
set -eu
f=services/knowledge/store.go

before='if q.TopK <= 0 {'
if ! grep -qF "$before" "$f"; then
	echo "g22c-topk-unbounded: target '$before' not found in $f" >&2
	exit 1
fi

perl -0777 -i -pe 's/\tif q\.TopK <= 0 \{/\tif false { \/\/ MUTANT g22c-topk-unbounded/' "$f"

if grep -qF "$before" "$f"; then
	echo "g22c-topk-unbounded: mutation did not apply — guard still present" >&2
	exit 1
fi
if ! grep -q 'MUTANT g22c-topk-unbounded' "$f"; then
	echo "g22c-topk-unbounded: replacement marker missing" >&2
	exit 1
fi
