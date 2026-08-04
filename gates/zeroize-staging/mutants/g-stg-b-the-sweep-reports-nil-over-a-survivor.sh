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
# THE SELF-CHECK IS PER-LOOP, NOT A COUNT — RE-AUTHORED 2026-08-04 (r61), AND THE COUNT IS WHY THIS SCRIPT
# ROTTED. It used to assert exactly ONE `survivors = append(survivors, err)` survived the mutation, on the
# reasoning that the prunable loop collects with the identical line so an absence is unsatisfiable. That
# reasoning was right and the NUMBER was a hostage: 24SPILL-P19 added a surplus-names loop and 24SPILL-P23
# added a litter loop, both collecting with the same line, so the survivor count went 2 -> 4 and this
# script reported ROT over a mutation that had landed perfectly.
#
#   ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION. REPAIR BY MEASURING THE PROPERTY.
#
# The property is per-loop and states itself: the PLAINTEXT loop must no longer collect, and each of the
# three REMOVAL loops must still collect. A fifth loop added tomorrow leaves all four of these true, which
# is the point — this check is about which loops report, not how many there are.
if perl -0ne 'exit(/for _, e := range sc\.plaintext \{\n\t\tif err := shredClassified/ ? 0 : 1)' "$f"; then
    echo "mutant g-stg-b: the plaintext loop still collects its error — the mutation did not land" >&2
    exit 1
fi
for loop in surplusNames prunable litter; do
    if ! perl -0ne 'exit(/for _, e := range sc\.'"${loop}"' \{\n\t\tif err := pruneClassified\(sc\.root, e\); err != nil \{\n\t\t\tsurvivors = append\(survivors, err\)/ ? 0 : 1)' "$f"; then
        echo "mutant g-stg-b: over-applied — the sc.${loop} removal loop no longer collects its error; this mutant is about the SHRED's error only." >&2
        exit 1
    fi
done
# ...and no OTHER path may report a failed DESTRUCTION, or the gate would go red for a reason this mutant
# did not cause. Exactly one shredClassified call site (this loop's), and it is now the discarding one.
if [ "$(grep -c 'shredClassified(sc.root,' "$f")" -ne 1 ] || ! grep -qF '_ = shredClassified(sc.root, e)' "$f"; then
    echo "mutant g-stg-b: expected exactly one shredClassified call site and for it to discard its error, found:" >&2
    grep -nF 'shredClassified(sc.root,' "$f" >&2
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
