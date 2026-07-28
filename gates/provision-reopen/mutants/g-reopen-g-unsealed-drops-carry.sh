#!/usr/bin/env sh
# MUTANT for G-REOPEN-g (the UNSEALED reopen carries the append-only record).
# Drops the record carry from knowledge.ReopenUnsealed — the exact unsealed twin of the 24PROV-P2 sealed
# defect, and the blind spot the builder flagged (REPORT-Q2-24PROV-P2-P3 HOLE #1): before G-REOPEN-g
# existed, NO deterministic gate observed this call, so this mutation went unseen. The fresh corpus carries
# only corpus tables, so with the carry gone the reopened served store reads as a COLD appliance.
# EFFECT: after an unsealed reopen the served record is empty -> G-REOPEN-g must go RED.
set -e
f="services/knowledge/store.go"
[ -f "$f" ] || { echo "mutant g: $f missing" >&2; exit 1; }
grep -qF 'if old != nil {' "$f" || { echo "mutant g: ReopenUnsealed carry guard not found" >&2; exit 1; }

# Disable the carry: the guard can never be true, so carryRecord is never called on the unsealed reopen.
perl -0pi -e 's/\Qif old != nil {\E/if old != nil \&\& false { \/\/ MUTANT g-reopen-g: unsealed reopen drops the record carry (24PROV-P2 unsealed twin)/' "$f"

# Verify against CODE: the guard was neutered and the marker is present.
grep -qF 'MUTANT g-reopen-g' "$f" || { echo "mutant g: marker not present after mutation" >&2; exit 1; }
grep -qF 'if old != nil && false {' "$f" || { echo "mutant g: carry guard not neutered" >&2; exit 1; }
echo "mutant g applied: unsealed reopen no longer carries the record"
