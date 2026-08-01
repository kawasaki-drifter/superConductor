#!/usr/bin/env sh
# MUTANT (G-KS-a, arm 4) — THE SURVIVOR RULE INVERTED. The pair is still detected and one member is still
# refused; the one refused is THE CANONICAL ID. The arguments to `DerivedFrom` are swapped, so the chunk
# marked `derived` is the victim and the newcomer is what reaches the model.
#
# KS-1(a) names this in as many words: "a route that drops the victim is not this route; it is the finding
# with an extra step" — "at most one of the colliding ids" is satisfied just as well by keeping `"X "` and
# dropping `X`, and that loses the same fact by the same mechanism. It is a plausible shipped bug: two
# same-typed string parameters in one call, and the relation's own doc comment is the only thing that says
# which is which. That is precisely the defect a gate must catch and a reader must not be relied on to.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-a-drop-the-victim: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}")" != "1" ]; then
    echo "g-ks-a-drop-the-victim: the collision predicate is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='if grounding.DerivedFrom(admitted[i].label, other) {' \
AFTER='if grounding.DerivedFrom(other, admitted[i].label) { // MUTANT g-ks-a-drop-the-victim: the CANONICAL id is the one refused' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-a-drop-the-victim' "${f}" || { echo "g-ks-a-drop-the-victim: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'grounding.DerivedFrom(other, admitted[i].label)' "${f}")" != "1" ]; then
    echo "g-ks-a-drop-the-victim: the swapped call was not written exactly once" >&2
    exit 1
fi
if grep -qF 'grounding.DerivedFrom(admitted[i].label, other)' "${f}"; then
    echo "g-ks-a-drop-the-victim: the original argument order survives — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF: the detection, the recording and pass 1 all stay. Only WHICH member is refused changes.
if ! grep -qF 'canonicalOf[i] = other' "${f}"; then
    echo "g-ks-a-drop-the-victim: over-applied — the canonical record was disturbed" >&2
    exit 1
fi
if ! grep -qF 'label, line, ok := CorpusChunkForContext(c.ID, c.Text)' "${f}"; then
    echo "g-ks-a-drop-the-victim: over-applied — pass 1 was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-a-drop-the-victim: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
