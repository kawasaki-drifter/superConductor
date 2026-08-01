#!/usr/bin/env sh
# MUTANT (G-KS-e, arm 1 — THE FINDING) — THE RECORD'S CLAIM IS ANSWERED BY WALKING THE DERIVATION CHAIN
# INSTEAD OF BY ASKING THE RESOLVER, AND EVERY ID IT NAMES REALLY DID SURVIVE.
#
# THIS IS `24GROUND-P8` RESTORED, and it is the ONLY mutation in this unit that reds a gate while leaving
# KS-4 perfectly true. The deleted `survivingCanonical` walked from the collision partner up the derivation
# relation to the first label still shown; over the chain {X, [X], [[X]]} it reached `X`, and `X` IS in the
# known-set. So:
#
#   G-KS-d arm 1 (the named id must have survived)          — GREEN. `X` survived.
#   G-KS-d arm 2 (the record must name a survivor)          — GREEN. It names one.
#   G-KS-c arms 1-2 (one line, unforgeable, attributing)    — GREEN. Nothing about the rendering changed.
#   G-KS-a / G-KS-b / G-KS-f (the partition itself)         — GREEN. Not one chunk moves.
#   G-KS-e arm 1(a)                                          — RED.  A citation of `[[X]]` reaches NOTHING.
#
# THAT LIST IS THE WHOLE ARGUMENT FOR KS-5 EXISTING. `citationForms` unwraps ONCE and never closes, by
# declared design (`24GROUND-P1`), so `X` is not a citation form of `[[X]]` at all and the two never
# collided. The operator is told "the chunk that keeps its place is X" — read the only way it can be read:
# these two collided, the content is still reachable through X, stop looking — and all three parts are
# false. Prover pass 73 measured it through the real assembly: C3 = 329 of 490 records.
#
# IT IS A REAL SHIPPABLE DEFECT AND NOT AN EXAM TRICK. It is the code that SHIPPED at `3eef520d`, accepted
# by a reviewer, with seventeen certified mutants in the tree and every gate green. It is also precisely the
# refactor a later round reaches for: `ResolveCitation(c.ID, kept)` looks like an indirection over a
# relation this package has already computed into `canonicalOf`, and walking it is "obviously" the same
# answer. It is a different answer, and the difference is the finding.
#
# ONE ANCHOR. `_ = c` rides along because the range variable's only remaining reader is the call being
# replaced, and a "declared and not used" compile error would read as ROT rather than as a defect.
#
# IT ALSO REDS ARM 4, AND THAT IS HONEST RATHER THAN SLOPPY. A chunk pass 1 refused has no collision partner
# at all, so the walk has nothing to start from and the record falls silent where a citation still reaches a
# survivor — the SAME wrong question, asked of the other branch. The `.gate` names arm 1 because arm 1 is
# what this mutant is for; `g-ks-e-silence-the-pass-one-claim` certifies arm 4 on its own.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-e-walk-the-chain: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE SUBSTITUTION USES (`H-b41-2`).
if [ "$(grep -cF 'survivor[i], survivorFound[i] = grounding.ResolveCitation(c.ID, kept)' "${f}")" != "1" ]; then
    echo "g-ks-e-walk-the-chain: the survivor resolution is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
# The walk needs the three things the deleted one needed, and each must be PRESENT or the restoration is not
# the historical mechanism: the collision partner, the admitted labels, and the shown-predicate.
if [ "$(grep -cF 'canonicalOf[i] = other' "${f}")" != "1" ]; then
    echo "g-ks-e-walk-the-chain: the collision partner is not recorded where this mutant expects — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF 'shown := func(label string) bool {' "${f}")" != "1" ]; then
    echo "g-ks-e-walk-the-chain: the shown-predicate is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF 'for _, label := range labels {' "${f}")" != "1" ]; then
    echo "g-ks-e-walk-the-chain: the admitted-label list is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='survivor[i], survivorFound[i] = grounding.ResolveCitation(c.ID, kept)' \
AFTER='_ = c // MUTANT g-ks-e-walk-the-chain: the derivation walk answers the record'"'"'s claim
		for at := canonicalOf[i]; at != ""; {
			if shown(at) {
				survivor[i], survivorFound[i] = at, true
				break
			}
			next := ""
			for _, other := range labels {
				if grounding.DerivedFrom(at, other) {
					next = other
					break
				}
			}
			at = next
		}' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-e-walk-the-chain' "${f}" || {
    echo "g-ks-e-walk-the-chain: marker absent" >&2; exit 1; }
# THE SUBSTITUTION LANDED WHERE IT WAS AIMED, AND THE WALK IS REALLY THERE.
if [ "$(grep -cF 'survivor[i], survivorFound[i] = at, true' "${f}")" != "1" ]; then
    echo "g-ks-e-walk-the-chain: the walk'"'"'s naming was not written exactly once" >&2
    exit 1
fi
if [ "$(grep -cF 'for at := canonicalOf[i]; at != ""; {' "${f}")" != "1" ]; then
    echo "g-ks-e-walk-the-chain: the walk loop was not written exactly once" >&2
    exit 1
fi
if [ "$(grep -cF 'grounding.ResolveCitation(c.ID, kept)' "${f}")" != "0" ]; then
    echo "g-ks-e-walk-the-chain: the resolver is still asked — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF, AND HERE IT IS THE ENTIRE POINT. Everything KS-1(a), KS-3 and KS-4 ask for must stay true
# under this mutation, or the red would be some other gate's and would certify some other property.
if ! grep -qF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}"; then
    echo "g-ks-e-walk-the-chain: over-applied — the collision reason was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'strconv.Quote(survivor[i])' "${f}")" != "1" ]; then
    echo "g-ks-e-walk-the-chain: over-applied — the escaping of the named id was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'reason += "The chunk that keeps its place is " + named +' "${f}")" != "1" ]; then
    echo "g-ks-e-walk-the-chain: over-applied — the survivor clause was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'dropped = append(dropped, DroppedChunk{' "${f}")" != "2" ]; then
    echo "g-ks-e-walk-the-chain: over-applied — a recording branch was disturbed" >&2
    exit 1
fi
# The PARTITION must be untouched: not one chunk may move, or this would red G-KS-a and re-litigate H-b40-2.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-e-walk-the-chain: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
if ! grep -qF 'case derived[i]:' "${f}"; then
    echo "g-ks-e-walk-the-chain: over-applied — the drop branch was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'if shown(label) {' "${f}")" != "1" ]; then
    echo "g-ks-e-walk-the-chain: over-applied — the projection of the known-set was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-e-walk-the-chain: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
