#!/usr/bin/env sh
# CERTIFYING MUTANT for gates/grounding-support (G-SUP-l, G-SUP-m, G-SUP-n) — owed at ACCEPTANCE
# (CONTRACT.md §10, SUP-3 amendment, 24GROUND-P38).
#
# ISOLATES the and-clause axis factBacks added on top of the pre-existing line axis (24GROUND-P23):
# revert chunkFacts/claimFacts from splitClauseUnits (line axis + and-clause axis) back to splitLines
# (line axis alone, support.go:934-935 pre-fix). This deletes exactly the fact boundary this amendment
# added and nothing else — splitAndClauses itself is left in the tree, just unreached from factBacks.
#
# G-SUP-l/m/n must each independently go RED (backs=true against want=false — the fabrication is
# admitted again, exactly the finding's own measurement before the fix). G-SUP-o/p must independently
# be shown to STILL refuse (they refuse via splitSentences' period boundary and via needing two
# independent cuts neither mechanism can supply — neither depends on the and-clause axis).
# G-SUP-i/j must independently be shown to STILL admit (SUP-2's admitsBlockRelocation path is wholly
# unrelated to the and-clause axis). A mutant that flipped any of those would mean this gate's five new
# rows were not actually isolating the and-clause axis — see the test's own per-case log (docs/04).
#
# Anchored on the call site itself, not a comment.
set -eu

F="api/grounding/support.go"

if ! grep -q 'chunkFacts := splitClauseUnits(sentence)' "$F"; then
	echo "MUTANT PRECONDITION FAILED: expected call site not found verbatim in $F" >&2
	exit 1
fi
if ! grep -q 'claimFacts := splitClauseUnits(claim)' "$F"; then
	echo "MUTANT PRECONDITION FAILED: expected call site not found verbatim in $F" >&2
	exit 1
fi

perl -pi -e 's/chunkFacts := splitClauseUnits\(sentence\)/chunkFacts := splitLines(sentence)/' "$F"
perl -pi -e 's/claimFacts := splitClauseUnits\(claim\)/claimFacts := splitLines(claim)/' "$F"

# Verify it applied, against CODE: factBacks no longer calls splitClauseUnits at all.
if grep -q 'splitClauseUnits(sentence)\|splitClauseUnits(claim)' "$F"; then
	echo "MUTANT DID NOT APPLY: factBacks still calls splitClauseUnits" >&2
	exit 1
fi
if ! grep -q 'chunkFacts := splitLines(sentence)' "$F"; then
	echo "MUTANT DID NOT APPLY: factBacks does not fall back to the bare line axis" >&2
	exit 1
fi
