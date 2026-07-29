#!/usr/bin/env sh
# MUTANT for G-STG-b (a failure is NAMED — the discarded-error half of 24STAGE-P2).
#
# THE DEFECT: the shred still attempts every artefact, but it throws away what shredFile told it. This is
# `_ = os.Remove(tmpPath)` in one character, on the one irreversible act on the box: the operator is told
# {"zeroized":true} over a mission that is still on the disk. It is the antipattern the 24ZERO-P3 sweep
# was built for and the one A04 cannot see, because A04 greps justfile/.pre-commit-config.yaml/scripts and
# this is Go.
#
# EFFECT: ShredStagingDir returns nil with an unshreddable canary-bearing corpus still present -> G-STG-b RED.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-b: $f missing" >&2; exit 1; }

if ! grep -qF 'if err := shredFile(p); err != nil {' "$f"; then
    echo "mutant g-stg-b: the shred's error branch not found — the mutant has ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	for _, p := range artefacts {\E\n\s*\Qif err := shredFile(p); err != nil {\E\n\s*\Qsurvivors = append(survivors, err)\E\n\s*\Q}\E\n\s*\Q}\E#\tfor _, p := range artefacts {\n\t\t_ = shredFile(p) // MUTANT g-stg-b: the destruction'"'"'s failure is discarded — `_ = os.Remove(tmpPath)` in one character\n\t}#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-b' "$f" || { echo "mutant g-stg-b: marker not present after mutation" >&2; exit 1; }
if grep -qF 'survivors = append(survivors, err)' "$f"; then
    echo "mutant g-stg-b: the shred's error is still collected — the mutation did not land" >&2
    exit 1
fi
# ...and the ONLY error left in the report must be the look-error. If a second path still reports a failed
# destruction the gate would go red for a reason this mutant did not cause.
if [ "$(grep -c 'survivors = append' "$f")" -ne 1 ]; then
    echo "mutant g-stg-b: expected exactly one surviving 'survivors = append' (the look-error), found $(grep -c 'survivors = append' "$f")" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-b: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-b applied: the staging shred discards what its destruction reported"
