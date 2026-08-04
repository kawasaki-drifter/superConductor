#!/usr/bin/env sh
# MUTANT for G-HJ-d (OPEN-FINDINGS 24SPILL-P22).
# THE DEFECT: the owned-root walk treats a job's chmod(d,0) as "I could not look" instead of restoring the
# descendable mode and re-walking. censusComplete goes false, containmentRefusal refuses every multi-named
# object, and the linked plaintext survives — the exact P22 harm. Expressed by narrowing the restore to
# operatorSupplied, i.e. the owned root no longer restores.
# EFFECT: G-HJ-d RED. Nothing else (path A already treats it as unknown).
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-hj-d: $f missing" >&2; exit 1; }
grep -qF 'own == applianceOwned && info != nil && info.IsDir() && !restored[p]' "$f" || {
  echo "mutant g-hj-d: anchor absent — ROTTED, re-author" >&2; exit 1; }
perl -0pi -e 's/own == applianceOwned && info != nil && info\.IsDir\(\) && !restored\[p\]/own == operatorSupplied \&\& info != nil \&\& info.IsDir() \&\& !restored[p] \/\* MUTANT g-hj-d: owned root no longer restores a chmod-0 dir; the census is blinded again *\//' "$f"
grep -qF 'MUTANT g-hj-d' "$f" || { echo "mutant g-hj-d: marker absent after mutation" >&2; exit 1; }
