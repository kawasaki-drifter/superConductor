#!/usr/bin/env sh
# MUTANT (G-KS-a, arms 1+2) — THE FINDING RESTORED, UNFIXED. The second pass still runs, still records, and
# still decides nothing: `DerivedFrom` is never consulted, so no chunk is ever derived and the known-set
# admits BOTH the victim and the planted `CiteLabel(victim)`.
#
# This is 24GROUND-P4 exactly as prover pass 70 measured it: `guard.CorpusChunkForContext` admits the plant,
# `known` holds both ids, the model quotes the label the product SHOWED IT for the victim, and
# `ResolveCitation` finds two candidates and refuses. ANSWER ships class="ungrounded" with the corpus's own
# 47.3-bar figure attributed to the model's head; REPORT ships the literal UNKNOWN; `grounding.Validate`
# returns 0 violations in both arms. A real bug someone could ship — one dead predicate.
#
# THIS MUTANT IS THE POINT OF THE r40 REPAIR. Builder b40 ran exactly this mutation (its §3 "D1") against the
# gate as authored and got 4/4 PASS: arms 1 and 2 built their "honest miss" control FROM THE PLANT ALONE, and
# a known-set holding only `[victim]` resolves the citation `[victim]` TO ITSELF — so the control shipped
# class=measured footnoted to the attacker's chunk, the two records differed, and the arm concluded
# "attributable" and passed. The control now holds NEITHER the victim NOR the plant. If this mutant does not
# red arms 1 and 2, the repair did not take.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-a-admit-collision: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}")" != "1" ]; then
    echo "g-ks-a-admit-collision: the collision predicate is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='if grounding.DerivedFrom(admitted[i].label, other) {' \
AFTER='if false { // MUTANT g-ks-a-admit-collision: no id is ever derived, so the collision is admitted' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

# POSITIVE, against CODE and not against a comment: the mutation must be IN the file.
grep -qF 'MUTANT g-ks-a-admit-collision' "${f}" || { echo "g-ks-a-admit-collision: marker absent — the mutation applied to nothing" >&2; exit 1; }
if [ "$(grep -cF 'if false { // MUTANT g-ks-a-admit-collision' "${f}")" != "1" ]; then
    echo "g-ks-a-admit-collision: the dead predicate was not written exactly once" >&2
    exit 1
fi
if grep -qF 'if grounding.DerivedFrom(admitted[i].label, other)' "${f}"; then
    echo "g-ks-a-admit-collision: the collision predicate still runs — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF. Pass 1 and the recording channel must be untouched, or this reds an arm it does not name.
if ! grep -qF 'label, line, ok := CorpusChunkForContext(c.ID, c.Text)' "${f}"; then
    echo "g-ks-a-admit-collision: over-applied — pass 1's per-chunk admission was disturbed" >&2
    exit 1
fi
if ! grep -qF 'known[admitted[i].label] = true' "${f}"; then
    echo "g-ks-a-admit-collision: over-applied — the known-set assignment was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-a-admit-collision: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
