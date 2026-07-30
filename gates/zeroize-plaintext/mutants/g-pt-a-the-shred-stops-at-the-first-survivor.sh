#!/usr/bin/env sh
# MUTANT (G-PT-a, second half) — THE IDIOMATIC LOOP: the first path that cannot be destroyed ends the
# shred, and the refusal names it alone.
#
# `if err := shredFile(p); err != nil { return err }` inside a range is what a Go programmer writes
# without thinking. It reads as correct at every review and it is wrong HERE, for the two reasons
# core/cryptoshred's G-SHRED-f gates one layer up:
#
#   (1) The operator asked for the mission's plaintext to be destroyed. A main DB that cannot be unlinked
#       is not a reason to leave the -wal — 103032 bytes of committed mission content, the prover's canary
#       — sitting beside it. Every path skipped is a piece of the mission that stays readable.
#   (2) The refusal cannot NAME every survivor unless every path was attempted, so the operator is handed
#       a partial list that reads like a complete one and stops looking after the first file.
#
# THIS MUTANT EXISTS BECAUSE THE BUILDER MEASURED THE GATE VACUOUS AGAINST IT (REPORT-24ZERO-P3 §3,
# H-pt-7 row 3: "shredDBFiles short-circuits on the first failure -> GREEN, 7/7"). G-PT-a asserted only
# that the refusal named `filepath.Base(main)` — which the FIRST survivor satisfies. The gate now asserts
# that it names every path in the working set, and this mutant is the certification that the amendment
# does something: it is GREEN against the pre-amendment gate and RED against the one in the tree.
# (Recorded in gates/zeroize-plaintext/CONTRACT.md's change log, entry 2.)
#
# G-PT-a must go RED.
set -eu

perl -0pi -e 's#\Qif err := shredFile(p); err != nil {\E\n\s*\Qsurvivors = append(survivors, err)\E\n\s*\Q}\E#if err := shredFile(p); err != nil {\n\t\t\treturn err // MUTANT g-pt-a: the first survivor ends the shred\n\t\t}#' \
    services/knowledge/seal_db.go

# Verify against CODE.
if ! grep -qF 'return err // MUTANT g-pt-a: the first survivor ends the shred' services/knowledge/seal_db.go; then
    echo "g-pt-a-the-shred-stops-at-the-first-survivor: mutation did not apply — every path is still attempted" >&2
    exit 1
fi
if grep -qF 'survivors = append(survivors, err)' services/knowledge/seal_db.go; then
    echo "g-pt-a-the-shred-stops-at-the-first-survivor: mutation did not apply — survivors are still collected" >&2
    exit 1
fi

# Over-application: the WORKING SET must be untouched — this mutant is about the paths that never get
# ATTEMPTED, not about which paths are in the list (that is the other G-PT-b mutant's subject), and the
# observation's own loop must be untouched or this reds G-PT-d as well.
if ! grep -qF 'for _, p := range dbWorkingSet(path) {' services/knowledge/seal_db.go; then
    echo "g-pt-a-the-shred-stops-at-the-first-survivor: over-applied — the destruction's working set was disturbed" >&2
    exit 1
fi
if ! grep -qF 'for _, p := range dbWorkingSet(workPath) {' services/knowledge/seal_db.go; then
    echo "g-pt-a-the-shred-stops-at-the-first-survivor: over-applied — the observation's working set (G-PT-d) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-a-the-shred-stops-at-the-first-survivor: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
