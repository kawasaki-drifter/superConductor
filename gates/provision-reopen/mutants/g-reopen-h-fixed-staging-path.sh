#!/usr/bin/env sh
# MUTANT for G-REOPEN-h (two sequential reopens at DISTINCT staging paths preserve the schema).
# Reverts the staging filename to a constant: both promoted staging files land at the same path (the old
# bug, before newStagePath() named a unique file per ingest). The rename lands on the file the live store
# still has open, so the WAL from the first open leaks into the second database and the schema is destroyed.
# EFFECT: the second reopen reads a database with no `record` table -> G-REOPEN-h must go RED.
set -e
f="gates/provision-reopen/g_reopen_h_distinct_staging_paths_test.go"
[ -f "$f" ] || { echo "mutant h: $f missing" >&2; exit 1; }
grep -qF 'corpus-bbb.db' "$f" || { echo "mutant h: distinct served path 2 not found" >&2; exit 1; }
grep -qF 'corpus-ccc.db' "$f" || { echo "mutant h: distinct served path 3 not found" >&2; exit 1; }

sed -i '' 's/corpus-bbb.db/corpus-aaa.db/g; s/corpus-ccc.db/corpus-aaa.db/g' "$f"

# Verify against the FILE, never against sed's exit code: neither distinct literal may survive.
# (`grep -q ... && { exit 1; }` would kill this script under `set -e` on the GOOD path — an AND-list's
# non-zero status is the script's status — so the check is written as an `if`.)
if grep -qF 'corpus-bbb.db' "$f"; then echo "mutant h: served path 2 still distinct" >&2; exit 1; fi
if grep -qF 'corpus-ccc.db' "$f"; then echo "mutant h: served path 3 still distinct" >&2; exit 1; fi
echo "mutant h applied: all three promotions land at the same served path"
