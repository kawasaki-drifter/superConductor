#!/usr/bin/env sh
# MUTANT (G-KS-a, arm 4) — THE CHEAP FIX: A POLICY ON AN ID'S FORM. Any corpus id containing the citation
# open-delimiter is refused, whatever else is in the corpus and whether or not anything collides.
#
# It greens arms 1, 2 and 3 and it is WRONG. `CitableID` admits any non-blank scheme ON PURPOSE
# (24GROUND-P1, citation.go:72-76); `planted.txt#3` and `0` are legitimate corpus ids; an appliance that can
# only cite corpora it wrote itself has no reason to hold one (docs/01 §7). KS-1 says it in as many words:
# the question is never "does this id look like one we would have chosen", it is "does this id, TOGETHER WITH
# ANOTHER ADMITTED ID, make one string mean two chunks". known_set.go's own header names this as the failure
# mode worth naming "because it is the cheap fix" — so it is exactly what a hurried shipped fix looks like.
#
# THIS MUTANT IS THE OTHER HALF OF THE r40 REPAIR. Builder b40 ran this mutation (its §3 "D3") against the
# gate as authored and got 4/4 PASS, though arm 4's own message says "refusing an id by its FORM is
# over-refusal": the arm asserted only that the VICTIM survives, and a bracket policy drops only the plant.
# Arm 4 now asks the anti-over-refusal question WHERE IT BELONGS — of each shape STANDING ALONE, where no
# collision can exist, so anything refused was refused for how it looks. If this mutant does not red arm 4,
# the H-b40-7 repair did not take.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-a-refuse-by-form: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'case derived[i]:' "${f}")" != "1" ]; then
    echo "g-ks-a-refuse-by-form: the drop branch is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='case derived[i]:' \
AFTER='case derived[i] || strings.Contains(c.ID, "["): // MUTANT g-ks-a-refuse-by-form: a policy on an id FORM' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-a-refuse-by-form' "${f}" || { echo "g-ks-a-refuse-by-form: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'strings.Contains(c.ID, "[")' "${f}")" != "1" ]; then
    echo "g-ks-a-refuse-by-form: the form policy was not written exactly once" >&2
    exit 1
fi
# GUARD THE DIFF: the real collision rule must SURVIVE beside the policy, or this becomes a different mutant.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-a-refuse-by-form: over-applied — the genuine collision predicate was disturbed" >&2
    exit 1
fi
if ! grep -qF 'label, line, ok := CorpusChunkForContext(c.ID, c.Text)' "${f}"; then
    echo "g-ks-a-refuse-by-form: over-applied — pass 1 was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-a-refuse-by-form: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
