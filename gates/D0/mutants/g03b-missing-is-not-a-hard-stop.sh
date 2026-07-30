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
#
# RE-AUTHORED 2026-07-30 (OPEN-FINDINGS 24RUN-P5, reviewer). The census below was `grep -c 'MISSING
# mutants for'` — UNANCHORED, over the one file in this repo whose comment mass exceeds its code. A
# comment-only commit (572ebf26) added a doc comment to `id_evidence` QUOTING the emitter's own text,
# the count went to 2, this mutant refused to apply, `--apply-all gates/D0` failed, and G0.3c — and
# with it the whole of gates/D0 — was RED at HEAD while the round reported 40/40 and 0 rot.
#
# The census is now anchored to a CODE-SHAPED LINE: leading whitespace followed immediately by the
# `echo`. A comment line in this file is `#` (optionally indented) and cannot match, however much of
# the emitter it reproduces. That remedy is not new — 24COST-P7 recorded it verbatim ("a doc comment
# quoting the code defeats a textual count"; anchor to `^[[:space:]]+`), and g02c, written in the same
# round as the breakage, does anchor and was unaffected. This is that lesson applied where it was not.
#
# What the census is FOR is unchanged: the perl below anchors on a `return 1` disambiguated by the
# echo above it, so a second emitter would mean the branch has been reshaped and the anchor is a guess.
set -eu

before="$(grep -cE '^[[:space:]]+echo "MISSING mutants for:' scripts/mutants.sh)"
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
