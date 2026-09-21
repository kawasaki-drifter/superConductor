#!/usr/bin/env sh
# CERTIFYING MUTANT for gates/grounding-support (G-SUP-q, G-SUP-r, G-SUP-s) — owed at ACCEPTANCE
# (CONTRACT.md §13, SUP-4 amendment, 24GROUND-P40).
#
# ISOLATES the >=2-quantity-bearing partial-split threshold the SUP-4 fix added on top of SUP-3's
# splitAndClauses: revert splitAndClauses' fallback condition from "quantityBearing < 2" back to
# "quantityBearing < len(segs)" (support.go:1025) — the pre-fix all-or-nothing rule, where ANY
# quantity-less segment pools every segment back into one unsplit line. This deletes exactly the
# per-clause partial-split discriminator this amendment added and nothing else — splitAndClauses'
# "and"-cutting itself, and every other condition, are left in the tree.
#
# G-SUP-q/r/s must each independently go RED (backs=true against want=false — the graft is admitted
# again, exactly the finding's own measurement before the fix). G-SUP-t must independently be shown to
# STILL admit (the genuine fact through the same hedge-clause chunk stays true regardless of whether
# the chunk is split, since factBacks' per-fact OR finds it either way). G-SUP-u must independently be
# shown to STILL refuse (a single-quantity-plus-hedge chunk has only one segment total, so
# quantityBearing < len(segs) and quantityBearing < 2 agree on it — unrelated to this axis).
# G-SUP-l..p (SUP-3's own arms, two- and three-clause, ALL segments quantity-bearing) must independently
# be shown to keep their required verdicts — quantityBearing == len(segs) for all of them, so neither
# threshold changes their split outcome. A mutant that flipped any of those would mean this gate's five
# new rows were not actually isolating the partial-quantity threshold — see the test's own per-case log
# (docs/04).
#
# Anchored on the call site itself, not a comment.
set -eu

F="api/grounding/support.go"

if ! grep -q 'if quantityBearing < 2 {' "$F"; then
	echo "MUTANT PRECONDITION FAILED: expected threshold not found verbatim in $F" >&2
	exit 1
fi

perl -pi -e 's/if quantityBearing < 2 \{/if quantityBearing < len(segs) {/' "$F"

# Verify it applied, against CODE: the >=2 partial threshold is gone, replaced by the all-or-nothing one.
if grep -q 'if quantityBearing < 2 {' "$F"; then
	echo "MUTANT DID NOT APPLY: splitAndClauses still uses the >=2 partial threshold" >&2
	exit 1
fi
if ! grep -q 'if quantityBearing < len(segs) {' "$F"; then
	echo "MUTANT DID NOT APPLY: splitAndClauses does not fall back to the all-or-nothing threshold" >&2
	exit 1
fi
