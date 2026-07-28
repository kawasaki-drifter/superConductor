#!/usr/bin/env sh
# MUTANT for G-REOPEN-b (loadout reopen is fail-closed — served snapshot byte-intact on refusal).
# On the REFUSED (malformed-loadout) path, clears the served roster to empty before returning the 4xx.
# A plausible "reset served state when a refresh is rejected" bug: the refusal is still legible (4xx),
# but the previously-served portfolio is now gone — a half-swap / not-byte-intact violation.
# EFFECT: after a refused refresh, GET /v1/roster no longer serves the prior loadout B -> G-REOPEN-b RED.
set -e
f="cmd/scd/provision_refresh_dark.go"
[ -f "$f" ] || { echo "mutant b: $f missing" >&2; exit 1; }
grep -qF 'log.Printf("scd: provision/refresh REFUSED' "$f" || { echo "mutant b: refuse-branch anchor not found" >&2; exit 1; }

perl -0pi -e 's/(\t\tlog\.Printf\("scd: provision\/refresh REFUSED)/\t\ts.loadout.Store(&router.Manifest{}) \/\/ MUTANT g-reopen-b: refused refresh clears served roster (fail-NOT-closed, half-swap)\n$1/' "$f"

# Verify against CODE: the clearing statement was inserted on the refuse path.
grep -qF 'MUTANT g-reopen-b' "$f" || { echo "mutant b: marker not present after mutation" >&2; exit 1; }
grep -qF 's.loadout.Store(&router.Manifest{})' "$f" || { echo "mutant b: clear statement not inserted" >&2; exit 1; }
echo "mutant b applied: refused refresh now clears the served roster"
