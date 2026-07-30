#!/usr/bin/env sh
# MUTANT (G0.3b) — MISSING becomes ADVISORY. The check still prints the uncovered gates; it just
# stops being a stop.
#
# The other half of G0.3b, and the half that is easiest to ship in good faith: someone runs the
# tree-wide coverage target, sees a long MISSING list they cannot clear today, and softens the exit
# code so the round is not blocked. The output is unchanged, so a human reading the log sees the
# same words. Every consumer that reads the EXIT CODE — `just mutants`, CI, and the reviewer's own
# acceptance step — now reports success over a unit whose gates are certified by nothing.
#
# That is the project's own recorded gotcha arriving from the other direction ("MEASURE THE COVERAGE
# DELTA, NEVER THE EXIT CODE"), and docs/04 A04: a control that reports success having observed a
# failure. G0.3b's half 1 asserts BOTH the word and the hard stop, and only the hard stop moves here
# — so this mutant also proves that half 1 is not satisfied by the message alone.
#
# Verified against CODE: the anchor is the `return 1` that terminates the MISSING branch, matched
# together with the final echo line above it so the many other `return 1`s in this file cannot match.
set -eu

before="$(grep -c 'MISSING mutants for' scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03b-missing-is-not-a-hard-stop: expected exactly 1 'MISSING mutants for' emitter in" >&2
    echo "                                 scripts/mutants.sh, found ${before}. The coverage verdict" >&2
    echo "                                 has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's#(it is re-authored, not deleted \(H-p4-5\)\."\n    )return 1#${1}return 0#' scripts/mutants.sh

if ! perl -0ne 'exit(/it is re-authored, not deleted \(H-p4-5\)\."\n    return 0/ ? 0 : 1)' scripts/mutants.sh; then
    echo "g03b-missing-is-not-a-hard-stop: the MISSING branch does not return 0 — mutation did not apply" >&2
    exit 1
fi
exit 0
