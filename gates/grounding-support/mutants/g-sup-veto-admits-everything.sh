#!/usr/bin/env sh
# CERTIFYING MUTANT for gates/grounding-support (G-SUP), owed at ACCEPTANCE (CONTRACT.md §4).
#
# THE FINDING'S OWN OWED MUTANT, named verbatim in CONTRACT.md §4: "weaken ChunkBacksClaim to `return true`".
# 24GROUND-P4 is that the veto ADMITS contradictions (a negation, a substituted number, a substituted entity,
# an inverted relation) as backing the claim — so the ungrounded->measured upgrade at attribute.go:68-69 fires
# on a chunk that CONTRADICTS the claim, shipping a `measured`, cited fabrication (docs/00:47, IMMUTABLE).
#
# `return true` is the maximal weakening: the veto admits EVERYTHING, so all four contradiction arms
# (G-SUP-a negation, G-SUP-b wrong-number, G-SUP-c wrong-entity, G-SUP-d inverted-relation) come back
# backs=true against want=false, and TestGSUP goes RED. It was GREEN before (the shipped three-condition veto
# refuses all four). This proves the gate's four contradiction arms observe the veto's refusal and are not
# vacuous — a veto that admits everything is exactly the defect.
#
# Anchored on the function's own body (the decision), not a comment. Applied by inserting the early return as
# the function's first statement; the shipped body below it becomes unreachable, which is not a compile error
# and is not vetted by `go test`.
set -eu

F="api/grounding/support.go"

# Insert `return true` as the first statement of ChunkBacksClaim. The signature line is unique in the tree.
perl -0777 -pi -e 's/(func ChunkBacksClaim\(chunkText, claim string\) bool \{\n)/$1\treturn true \/\/ g-sup mutant: veto admits everything (24GROUND-P4)\n/' "$F"

# Verify it applied, against CODE (comments are not evidence): the early return now sits immediately under the
# signature.
if ! grep -q 'return true // g-sup mutant: veto admits everything' "$F"; then
	echo "MUTANT DID NOT APPLY: ChunkBacksClaim does not begin with the injected 'return true'" >&2
	exit 1
fi
