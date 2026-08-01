#!/usr/bin/env sh
# MUTANT (G-KS-a, arm 3) — THE RELATION WIDENED UNTIL IT IS NOT A RELATION. Any two DISTINCT admitted ids are
# treated as colliding, so an ordinary collision-free corpus of well-formed sha256 ids loses every chunk.
#
# A known-set builder that refuses collisions by refusing everything is trivially safe and destroys the
# product — docs/01 §7's over-refusal, the failure the anti-vacuity arm exists for. It is the shape a widening
# gets to by one careless step: this row's fix IS a widening of what counts as a collision (24GROUND-P5 asks
# for another), and the direction of travel is exactly this way. Note what it also destroys: the relation
# stops being antisymmetric, so BOTH members of every pair are dropped and the one-sweep-no-fixpoint argument
# quietly stops holding — which is the concrete harm the anti-vacuity arm converts into a red.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-a-collide-everything: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}")" != "1" ]; then
    echo "g-ks-a-collide-everything: the collision predicate is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='if grounding.DerivedFrom(admitted[i].label, other) {' \
AFTER='if other != admitted[i].label { // MUTANT g-ks-a-collide-everything: any two distinct ids collide' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-a-collide-everything' "${f}" || { echo "g-ks-a-collide-everything: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'if other != admitted[i].label { // MUTANT g-ks-a-collide-everything' "${f}")" != "1" ]; then
    echo "g-ks-a-collide-everything: the widened predicate was not written exactly once" >&2
    exit 1
fi
if grep -qF 'grounding.DerivedFrom(' "${f}"; then
    echo "g-ks-a-collide-everything: the genuine relation is still consulted — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF: pass 1 and the recording channel stay; only what counts as a collision widens.
if ! grep -qF 'label, line, ok := CorpusChunkForContext(c.ID, c.Text)' "${f}"; then
    echo "g-ks-a-collide-everything: over-applied — pass 1 was disturbed" >&2
    exit 1
fi
if ! grep -qF 'known[admitted[i].label] = true' "${f}"; then
    echo "g-ks-a-collide-everything: over-applied — the known-set assignment was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-a-collide-everything: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
