#!/usr/bin/env sh
# CERTIFYING MUTANT for gates/grounding-support (G-SUP), condition (3) — owed at ACCEPTANCE (CONTRACT.md §4).
#
# ISOLATES G-SUP-d (INVERTED RELATION). Condition (3), the adjacency/bigram check (support.go:75-80), is the
# ONLY one of the three that refuses "B exceeds A" cited to a chunk that states "A exceeds B": coverage (1)
# passes (identical token bag) and polarity (2) passes (both non-negated), so ONLY the bigram
# (exceeds, coolant) the claim needs but the chunk never writes refuses it. Delete the adjacency check and
# the inverted-relation arm comes back backs=true against want=false, so TestGSUP goes RED. It was GREEN
# before. This proves condition (3) is load-bearing and not dead code — an inverted relation is a
# `measured`, cited fabrication cited to the chunk that states the OPPOSITE ordering (docs/00:47).
#
# The two controls are unaffected (ctl_supported stays true via (1)+(2); ctl_unrelated stays false via (1)),
# so the mutant reds exactly the arm the deleted condition guards and nothing adjacent (docs/04). adjacentPairs
# becomes an unused package function, which is not a Go compile error.
#
# Anchored on the adjacency loop itself (the check), not a comment.
set -eu

F="api/grounding/support.go"

# Delete the entire condition-(3) block: the chunkBigrams construction and the claim-bigram containment loop.
perl -0777 -pi -e 's/\tchunkBigrams := adjacentPairs\(chunkToks\)\n\tfor bg := range adjacentPairs\(claimToks\) \{\n\t\tif !chunkBigrams\[bg\] \{\n\t\t\treturn false\n\t\t\}\n\t\}\n\n//' "$F"

# Verify it applied, against CODE: the adjacency check is gone.
if grep -q 'chunkBigrams := adjacentPairs(chunkToks)' "$F"; then
	echo "MUTANT DID NOT APPLY: the condition-(3) adjacency check still guards ChunkBacksClaim" >&2
	exit 1
fi
if grep -q 'if !chunkBigrams\[bg\]' "$F"; then
	echo "MUTANT DID NOT APPLY: the claim-bigram containment loop survives" >&2
	exit 1
fi
