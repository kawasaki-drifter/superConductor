#!/usr/bin/env sh
# MUTANT for G-REOPEN-a (loadout reopen takes effect on the SERVED roster, live re-read).
# Deletes the in-process served-loadout swap on a successful refresh — reproduces the exact pre-Q2
# next-boot behaviour (the file is renamed on disk but s.loadout, read by handleRoster, is untouched).
# A real docs/04 timestamp-lie: "refreshed" would be true only after a restart.
# EFFECT: GET /v1/roster no longer serves the refreshed portfolio -> G-REOPEN-a must go RED.
set -e
f="cmd/scd/provision_refresh_dark.go"
[ -f "$f" ] || { echo "mutant a: $f missing" >&2; exit 1; }
grep -qF 's.loadout.Store(&served)' "$f" || { echo "mutant a: target 's.loadout.Store(&served)' not found" >&2; exit 1; }

perl -0pi -e 's/\Qs.loadout.Store(&served)\E/_ = served \/\/ MUTANT g-reopen-a: served loadout NOT swapped (next-boot timestamp-lie)/' "$f"

# Verify against CODE, not a comment: the swap call is gone and the marker is present.
if grep -qF 's.loadout.Store(&served)' "$f"; then echo "mutant a: swap still present after mutation" >&2; exit 1; fi
grep -qF 'MUTANT g-reopen-a' "$f" || { echo "mutant a: marker not present after mutation" >&2; exit 1; }
echo "mutant a applied: served-loadout swap removed"
