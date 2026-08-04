#!/usr/bin/env sh
# MUTANT for G-STG-b, second half (a failure does NOT abandon the rest).
#
# THE DEFECT: the shred returns on the first artefact it cannot destroy. Reported honestly — so it passes
# the first half of G-STG-b — and every artefact after that one is left readable on durable storage. It is
# the ordinary way to write this loop, and CONTRACT.md §3 forbids it for the reason core/cryptoshred runs
# every half after a failure: an artefact that cannot be unlinked is not a reason to leave the one beside
# it readable, and a refusal cannot name every survivor unless every path was tried.
#
# EFFECT: the artefacts ordered after the unshreddable one survive with their canary -> G-STG-b RED on the
# "survived alongside" check.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-b2: $f missing" >&2; exit 1; }

# RE-ANCHORED 2026-08-04 (r61), AND THE ANCHOR WAS THE PROBLEM, NOT THE COUNT ALONE. This script matched a
# BARE `survivors = append(survivors, err)` at three tabs, with no /g, so it rewrote THE FIRST ONE IN THE
# FILE. That was the shred's while the shred's was first. 24SPILL-P19 then put a surplus-names loop AHEAD
# of it and 24SPILL-P23 added a litter loop after, all four collecting with the identical line at the
# identical indentation — so the mutation started landing on the SURPLUS-NAMES loop, a different defect
# entirely, and the count self-check (which is what actually fired) reported ROT.
#
#   ⭐ AN ANCHOR THAT IS NOT UNIQUE IS A HYPOTHESIS ABOUT FILE ORDER.
#
# It now matches the PLAINTEXT loop's whole block, which names the loop it means, and the self-checks are
# per-loop properties rather than a survivor count.
if ! perl -0ne 'exit(/for _, e := range sc\.plaintext \{\n\t\tif err := shredClassified\(sc\.root, e\); err != nil \{\n\t\t\tsurvivors = append\(survivors, err\)/ ? 0 : 1)' "$f"; then
    echo "mutant g-stg-b2: the plaintext loop's collect-and-continue branch not found — the mutant has ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	for _, e := range sc.plaintext {\E\n\t\t\Qif err := shredClassified(sc.root, e); err != nil {\E\n\t\t\t\Qsurvivors = append(survivors, err)\E#\tfor _, e := range sc.plaintext \{\n\t\tif err := shredClassified(sc.root, e); err != nil \{\n\t\t\treturn err // MUTANT g-stg-b2: the first survivor aborts the destruction — everything after it stays readable#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-b2' "$f" || { echo "mutant g-stg-b2: marker not present after mutation" >&2; exit 1; }
if ! grep -qF 'return err // MUTANT g-stg-b2' "$f"; then
    echo "mutant g-stg-b2: the early return was not written" >&2
    exit 1
fi
# The PLAINTEXT loop must no longer collect...
if perl -0ne 'exit(/for _, e := range sc\.plaintext \{\n\t\tif err := shredClassified\(sc\.root, e\); err != nil \{\n\t\t\tsurvivors = append/ ? 0 : 1)' "$f"; then
    echo "mutant g-stg-b2: the plaintext loop still collects — the mutation landed somewhere else" >&2
    exit 1
fi
# ...and each REMOVAL loop must still collect, or this is a different, wider defect than the one named.
for loop in surplusNames prunable litter; do
    if ! perl -0ne 'exit(/for _, e := range sc\.'"${loop}"' \{\n\t\tif err := pruneClassified\(sc\.root, e\); err != nil \{\n\t\t\tsurvivors = append\(survivors, err\)/ ? 0 : 1)' "$f"; then
        echo "mutant g-stg-b2: over-applied — the sc.${loop} removal loop no longer collects its error" >&2
        exit 1
    fi
done

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-b2: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-b2 applied: the staging shred stops at the first artefact it cannot destroy"
