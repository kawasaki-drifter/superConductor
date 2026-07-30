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
#
# RE-ANCHORED 2026-07-29 at the 24STAGE-P3 acceptance (reviewer; rot found and diagnosed by the builder,
# REPORT-24STAGE-P3-24SWEEP-P2-builder.md §4(a), and correctly left alone because it is under gates/). ONLY
# THE RANGE EXPRESSION MOVED: `for _, p := range artefacts` became `for _, p := range sc.plaintext` when the
# traversal started classifying. The loop body, the mutation and the defect are identical.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-b: $f missing" >&2; exit 1; }

if ! grep -qF 'if err := shredClassified(sc.root, e); err != nil {' "$f"; then
    echo "mutant g-stg-b: the shred's error branch not found — the mutant has ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	for _, e := range sc.plaintext {\E\n\s*\Qif err := shredClassified(sc.root, e); err != nil {\E\n\s*\Qsurvivors = append(survivors, err)\E\n\s*\Q}\E\n\s*\Q}\E#\tfor _, e := range sc.plaintext {\n\t\t_ = shredClassified(sc.root, e) // MUTANT g-stg-b: the destruction'"'"'s failure is discarded — `_ = os.Remove(tmpPath)` in one character\n\t}#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-b' "$f" || { echo "mutant g-stg-b: marker not present after mutation" >&2; exit 1; }
if grep -qF 'survivors = append(survivors, err)' "$f"; then
    echo "mutant g-stg-b: the shred's error is still collected — the mutation did not land" >&2
    exit 1
fi
# ...and no OTHER path may report a failed DESTRUCTION, or the gate would go red for a reason this mutant
# did not cause. Exactly one shredClassified call site (this loop's), and it is now the discarding one.
if [ "$(grep -c 'shredClassified(' "$f")" -ne 1 ] || ! grep -qF '_ = shredClassified(sc.root, e)' "$f"; then
    echo "mutant g-stg-b: expected exactly one shredClassified call site and for it to discard its error, found:" >&2
    grep -nF 'shredClassified(' "$f" >&2
    exit 1
fi
# The REPORTING paths that are not the destruction's own must be intact — the refusals and the look-errors.
# Removing them too would make this mutant a second, different defect (24STAGE-P3's obligation 4), and a
# mutant that reds for a reason it did not name certifies nothing about the gate.
for keep in 'survivors = append(survivors, sc.refusals...)' 'survivors = append(survivors, sc.unknown...)'; do
    if ! grep -qF "${keep}" "$f"; then
        echo "mutant g-stg-b: over-applied — '${keep}' is gone; this mutant is about the DESTRUCTION's error only." >&2
        exit 1
    fi
done

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-b: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-b applied: the staging shred discards what its destruction reported"
