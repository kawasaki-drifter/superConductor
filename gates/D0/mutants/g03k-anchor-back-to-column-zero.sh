#!/usr/bin/env sh
# MUTANT (G0.3k, arm 1) — `gate_tests`'s anchor goes back to column 0, so a legal, `-run`-targetable,
# tab-indented top-level gate is not enumerated at all.
#
# OPEN-FINDINGS 24MUT-P6 (LOW), reproduced exactly. `F-fd-2` upgraded this scanner from a grep to a state
# machine that tracks raw strings and block comments and LEFT ITS ANCHOR AT GREP GRADE. `^func` carries an
# unstated second condition — *and at column 0* — which is a property of gofmt, not of Go.
#
# AND THE FALL-THROUGH IS WHAT MAKES IT A FALSE COVER RATHER THAN A REFUSAL: in a multi-gate-file directory
# a file the scanner finds zero names in `continue`s with no `missing` entry, so the gate is not
# enumerated, not flagged, and reads covered. 21 of 33 gate directories take that route.
#
# A REAL BUG SOMEONE COULD SHIP — it is the bug that WAS shipped, twice, and the standing 143/143 (now
# 156/156) go/parser validation cannot see it in either direction: every file in that corpus is gofmt'd, so
# the corpus cannot contain the counterexample. A validation that will print the same number the day the
# anchor breaks is the reason this needs a gate and not a re-measurement.
#
# ATTRIBUTION. This reddens ARM 1 only. In arm 2 the indented gate is equally invisible, so nothing is
# flagged and the unit still reads covered — which is precisely the header's warning that arm 2 is green
# today FOR A REASON THE FIX REPLACES.
#
# Verified against CODE (scripts/mutants.sh, gate_tests): six-space indent, one occurrence. The name
# extraction one line below is deliberately LEFT ALONE — this mutant is the anchor, and a mutation that
# changes two things certifies neither.
set -eu

OLD='      if (state == "" && line ~ /^[[:blank:]]*func[[:blank:]]+Test/) {'
NEW='      if (state == "" && line ~ /^func[[:blank:]]+Test/) { # MUTANT g03k-anchor-back-to-column-zero'
export OLD NEW

before="$(grep -cF -- "${OLD}" scripts/mutants.sh)"
if [ "${before}" -ne 1 ]; then
    echo "g03k-anchor-back-to-column-zero: expected exactly 1 declaration anchor in scripts/mutants.sh," >&2
    echo "                                 found ${before}. gate_tests has been reshaped — re-author." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' scripts/mutants.sh

if grep -qF -- "${OLD}" scripts/mutants.sh; then
    echo "g03k-anchor-back-to-column-zero: the blank-tolerant anchor survived — did not apply." >&2
    exit 1
fi
if ! grep -qF -- "${NEW}" scripts/mutants.sh; then
    echo "g03k-anchor-back-to-column-zero: the replacement is not present — did not apply." >&2
    exit 1
fi
exit 0
