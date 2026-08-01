#!/usr/bin/env sh
# MUTANT (G-KS-a, arm 2) — the same mutation as g-ks-a-admit-collision, judged at the SIBLING SITE.
#
# A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS, and the two assembly sites have never both been certified
# by one mutant: `.gate` names one -run pattern, so a mutant whose pattern is arm 1 says nothing about arm 2.
# The stake at the REPORT site is higher and report.go names it in its own source — an ungroundable line
# becomes the literal UNKNOWN, so "the report loses a fact it holds", which docs/00 §2 puts at the top of the
# failure list. Arm 2 was vacuous for the same reason arm 1 was (its control was the plant alone) and it gets
# its own certification of the same repair.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-a-admit-collision-report: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}")" != "1" ]; then
    echo "g-ks-a-admit-collision-report: the collision predicate is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='if grounding.DerivedFrom(admitted[i].label, other) {' \
AFTER='if false { // MUTANT g-ks-a-admit-collision-report: no id is ever derived, so the collision is admitted' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-a-admit-collision-report' "${f}" || { echo "g-ks-a-admit-collision-report: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'if false { // MUTANT g-ks-a-admit-collision-report' "${f}")" != "1" ]; then
    echo "g-ks-a-admit-collision-report: the dead predicate was not written exactly once" >&2
    exit 1
fi
if grep -qF 'if grounding.DerivedFrom(admitted[i].label, other)' "${f}"; then
    echo "g-ks-a-admit-collision-report: the collision predicate still runs" >&2
    exit 1
fi
if ! grep -qF 'label, line, ok := CorpusChunkForContext(c.ID, c.Text)' "${f}"; then
    echo "g-ks-a-admit-collision-report: over-applied — pass 1 was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-a-admit-collision-report: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
