#!/usr/bin/env sh
# MUTANT (G-PT-c) — THE OBSERVATION IS A CONSTANT, AND THE CONSTANT IS "GONE".
#
# A present file is never recorded. The loop still walks the whole working set, still separates
# fs.ErrNotExist from a real stat failure, still returns (false, err) when it cannot tell — every branch
# an eye passes over survives. What is deleted is the single append that lets a file that IS THERE reach
# the verdict, so the function answers `true` for every mission it is ever asked about.
#
# This is the defect the whole unit is built around, moved from the destruction into the observation, and
# it is the worse half: cryptoshred.Shred's nine certified mutants are all correct over a Gone that
# answers a constant, and the confirm boundary then answers 200 {"zeroized":true} on no evidence at all.
# The gate's own header names it — "a WorkingPlaintextGone hard-wired to false satisfies G-PT-c, G-PT-d
# and G-PT-e" — this is the same hard-wiring in the direction that is unrecoverable.
#
# COLLATERAL, stated rather than discovered later: this also reds G-PT-d (a lone surviving sidecar reads
# as gone) and G-PT-g step 1 (an open mission reads as destroyed). G-PT-d's OWN certification is the
# main-path-only mutant beside this one, which reds G-PT-d and leaves G-PT-c green — the two together are
# what show the gates are independently alive.
#
# G-PT-c must go RED.
set -eu

perl -0pi -e 's#\Qpresent = append(present, p)\E#continue // MUTANT g-pt-c: a file that is THERE is never recorded#' \
    services/knowledge/seal_db.go

# Verify against CODE.
if grep -qF 'present = append(present, p)' services/knowledge/seal_db.go; then
    echo "g-pt-c-the-observation-answers-gone: mutation did not apply — a present file is still recorded" >&2
    exit 1
fi
if ! grep -qF 'MUTANT g-pt-c: a file that is THERE is never recorded' services/knowledge/seal_db.go; then
    echo "g-pt-c-the-observation-answers-gone: mutation did not apply — the marker is absent" >&2
    exit 1
fi

# Over-application: the cannot-tell arm (G-PT-e) and the still-there verdict must both survive as CODE —
# the verdict is now unreachable, which is the point, but deleting it as well would make this mutant a
# rewrite of the function rather than the deletion of one property.
if ! grep -qF 'if len(present) > 0 {' services/knowledge/seal_db.go; then
    echo "g-pt-c-the-observation-answers-gone: over-applied — the still-there verdict was disturbed" >&2
    exit 1
fi
if ! grep -qF 'return false, errors.Join(unknown...)' services/knowledge/seal_db.go; then
    echo "g-pt-c-the-observation-answers-gone: over-applied — the cannot-tell verdict (G-PT-e) was disturbed" >&2
    exit 1
fi
# ...and the DESTRUCTION is untouched: this is a defect in what the box knows, not in what it does.
if ! grep -qF 'IS STILL THERE after the shred' services/knowledge/seal_db.go; then
    echo "g-pt-c-the-observation-answers-gone: over-applied — the destruction's verdict (G-PT-a) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-c-the-observation-answers-gone: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
