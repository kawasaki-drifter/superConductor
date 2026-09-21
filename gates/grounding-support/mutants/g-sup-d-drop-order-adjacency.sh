#!/usr/bin/env sh
# CERTIFYING MUTANT for gates/grounding-support (G-SUP), condition (3) — owed at ACCEPTANCE (CONTRACT.md §4).
#
# ISOLATES G-SUP-d (INVERTED RELATION). Condition (3), the adjacency/bigram check (support.go:2258-2288), is
# the ONLY one of the three that refuses "B exceeds A" cited to a chunk that states "A exceeds B": coverage
# (1) passes (identical token bag) and polarity (2) passes (both non-negated), so ONLY the bigram
# (exceeds, coolant) the claim needs but the chunk never writes refuses it. Delete condition (3) in full — the
# bigram-containment loop AND the SUP-2 admitsBlockRelocation fallback the builder added alongside it
# (24GROUND-P37, CONTRACT.md §5) — and the inverted-relation arm comes back backs=true against want=false, so
# TestGSUP goes RED. It was GREEN before. This proves condition (3) is load-bearing and not dead code — an
# inverted relation is a `measured`, cited fabrication cited to the chunk that states the OPPOSITE ordering
# (docs/00:47).
#
# REPAIRED 2026-09-21 (this reviewer round): the builder's SUP-2 fix restructured condition (3) from a bare
# "return false inside the loop" into an `orderOK` flag consulted after the loop, guarded by
# `!orderOK && !admitsBlockRelocation(...)`. The original perl pattern below matched the pre-SUP-2 text
# verbatim and stopped matching once that text changed — FAILED TO APPLY, not a code regression. Updated to
# match the current three-statement shape (chunkBigrams / orderOK loop / guarded return) so the mutant deletes
# the same semantic thing — the entire refusal path condition (3) offers — under the new code shape.
#
# The two controls are unaffected (ctl_supported stays true via (1)+(2); ctl_unrelated stays false via (1)).
# G-SUP-k (relation_inversion_with_numeric_value) ALSO flips to backs=true under this mutant — expected and
# correct, since it is condition (3)'s OTHER inversion arm and this mutant deletes condition (3) whole, not
# just SUP-2's fallback (that narrower isolation is g-sup-ij-drop-block-relocation.sh). adjacentPairs and
# admitsBlockRelocation become unused package functions, which is not a Go compile error.
#
# Anchored on the adjacency loop and the SUP-2 guard themselves (the checks), not a comment.
set -eu

F="api/grounding/support.go"

# Delete the entire condition-(3) block: chunkBigrams construction, the orderOK containment loop, and the
# SUP-2 admitsBlockRelocation guard.
perl -0777 -pi -e 's/\tchunkBigrams := adjacentPairs\(chunkToks\)\n\torderOK := true\n\tfor bg := range adjacentPairs\(claimToks\) \{\n\t\tif !chunkBigrams\[bg\] \{\n\t\t\torderOK = false\n\t\t\tbreak\n\t\t\}\n\t\}\n\tif !orderOK && !admitsBlockRelocation\(chunkToks, claimToks\) \{\n\t\treturn false\n\t\}\n\n//' "$F"

# Verify it applied, against CODE: the adjacency check and the SUP-2 guard are both gone.
if grep -q 'chunkBigrams := adjacentPairs(chunkToks)' "$F"; then
	echo "MUTANT DID NOT APPLY: the condition-(3) adjacency check still guards ChunkBacksClaim" >&2
	exit 1
fi
if grep -q 'orderOK' "$F"; then
	echo "MUTANT DID NOT APPLY: the orderOK containment loop survives" >&2
	exit 1
fi
if grep -q 'admitsBlockRelocation(chunkToks, claimToks)' "$F"; then
	echo "MUTANT DID NOT APPLY: the SUP-2 admitsBlockRelocation guard survives" >&2
	exit 1
fi
