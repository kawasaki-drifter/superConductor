#!/usr/bin/env sh
# MUTANT for G-HJ-e (OPEN-FINDINGS 24SPILL-P23).
# THE DEFECT: a device/socket/fifo the job left in the owned root is REFUSED (joins refusals) instead of
# being removed as litter — every future zeroize a standing 500 with no plaintext at stake. Expressed by
# routing the litter append to refusals.
# EFFECT: G-HJ-e RED (its fifo/socket/device arm). Controls untouched (they carry no such node).
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-hj-e: $f missing" >&2; exit 1; }
grep -qF 'sc.litter = append(sc.litter, entry)' "$f" || {
  echo "mutant g-hj-e: anchor absent — ROTTED, re-author" >&2; exit 1; }
perl -0pi -e 's/sc\.litter = append\(sc\.litter, entry\)/sc.refusals = append(sc.refusals, fmt.Errorf("%q: MUTANT g-hj-e: litter refused not removed", p)) \/\/ was: sc.litter = append(sc.litter, entry)/' "$f"
grep -qF 'MUTANT g-hj-e' "$f" || { echo "mutant g-hj-e: marker absent after mutation" >&2; exit 1; }
