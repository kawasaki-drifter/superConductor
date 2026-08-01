#!/usr/bin/env sh
# MUTANT (G-KS-b, leg 1 — ANTI-OVER-REFUSAL, ASKED OF ONE ID ALONE) — A POLICY ON HOW AN ID LOOKS.
#
# The set builder stops asking whether this id, TOGETHER WITH ANOTHER ADMITTED ID, makes one string mean two
# chunks, and starts asking whether it looks like one the product would have chosen: any label with
# surrounding whitespace is refused, on its own, with no other chunk in the corpus.
#
# THIS IS THE CHEAPEST WRONG FIX FOR THIS ROW AND THE CONTRACT SAYS SO IN ADVANCE. KS-1's "what this does not
# do" names it, `CitableID` admits any non-blank scheme deliberately (`24GROUND-P1`, `citation.go:72-76`),
# `docs/01` §7 rules out an appliance that can only cite corpora it wrote itself, and `H-b40-7` records that
# the previous version of `G-KS-a` arm 4 CLAIMED to fail exactly this and did not — a fix refusing every id
# containing `[` passed all four arms. Leg 1 is that assertion moved to the level the property lives at: a
# one-chunk corpus has no pair, so anything refused here was refused for its FORM and nothing else.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-b-refuse-the-padded: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE MUTATION ANCHORS ON — one anchor, one check (H-b41-2).
BEFORE='		for _, other := range labels {
			if grounding.DerivedFrom(admitted[i].label, other) {
'
if [ "$(BEFORE="${BEFORE}" perl -0ne 'my $n = () = /\Q$ENV{BEFORE}\E/g; print "$n\n"' "${f}")" != "1" ]; then
    echo "g-ks-b-refuse-the-padded: the collision sweep is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE="${BEFORE}" \
AFTER='		// MUTANT g-ks-b-refuse-the-padded: a policy on an ID FORM, decided without looking at any
		// other chunk — which is precisely what KS-1 says it does not license.
		if strings.TrimSpace(admitted[i].label) != admitted[i].label {
			derived[i] = true
			canonicalOf[i] = admitted[i].label
			continue
		}
		for _, other := range labels {
			if grounding.DerivedFrom(admitted[i].label, other) {
' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-b-refuse-the-padded' "${f}" || {
    echo "g-ks-b-refuse-the-padded: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'if strings.TrimSpace(admitted[i].label) != admitted[i].label {' "${f}")" != "1" ]; then
    echo "g-ks-b-refuse-the-padded: the form policy was not written exactly once — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF: the real relation must SURVIVE beside the policy, not be replaced by it. A mutant that
# deleted the collision check would red for the opposite reason and certify the wrong leg.
if [ "$(grep -cF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}")" != "1" ]; then
    echo "g-ks-b-refuse-the-padded: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
# And the two recording branches must be untouched: this mutant changes WHO is dropped, never whether a drop
# is recorded. If the record went too, it would red G-KS-c and G-KS-a arm 1 for an unrelated reason.
if ! grep -qF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}"; then
    echo "g-ks-b-refuse-the-padded: over-applied — the collision reason was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-b-refuse-the-padded: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
