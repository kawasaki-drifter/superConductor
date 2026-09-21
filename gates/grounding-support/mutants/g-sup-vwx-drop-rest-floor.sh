#!/usr/bin/env sh
# CERTIFYING MUTANT for gates/grounding-support (G-SUP-v, G-SUP-w, G-SUP-x) — owed at ACCEPTANCE
# (CONTRACT.md §16, SUP-5 amendment, 24GROUND-P39).
#
# ISOLATES the >=2-token floor SUP-5 imposed on admitsBlockRelocation's "rest" half (support.go:3200):
# revert `len(rest) >= 2 && containsRun(...)` back to plain `containsRun(...)` — the pre-fix state where
# a single dangling token satisfies "rest" on the same footing as a genuine multi-token remainder. This
# deletes exactly the length floor this amendment added; "block"'s own pre-existing >=2 floor (the loop
# bound `end := start + 2`) and every other condition are left in the tree.
#
# G-SUP-v/w/x must each independently go RED (backs=true against want=false — the chunk-sentence-plus-
# one-dangling-token fabrication is admitted again, exactly the finding's own measurement before the
# fix). G-SUP-y/z must independently be shown to STILL admit (each sentence's own genuine fact, no
# dangling extra, is unaffected by "rest"'s floor since there is no dangling token to satisfy it either
# way). G-SUP-i/j (SUP-2's frozen genuine-relocation admits) must independently be shown to STILL admit —
# their own "rest" already spans most of the claim, not one token, so removing the floor cannot flip them
# from true to false; a mutant that also disturbed those would mean this gate's three new rows were not
# actually isolating the "rest" floor.
#
# Anchored on the call site itself, not a comment.
set -eu

F="api/grounding/support.go"

if ! grep -q 'if len(rest) >= 2 && containsRun(chunkToks, block) && containsRun(chunkToks, rest) {' "$F"; then
	echo "MUTANT PRECONDITION FAILED: expected rest-floor condition not found verbatim in $F" >&2
	exit 1
fi

perl -pi -e 's/if len\(rest\) >= 2 && containsRun\(chunkToks, block\) && containsRun\(chunkToks, rest\) \{/if containsRun(chunkToks, block) \&\& containsRun(chunkToks, rest) {/' "$F"

# Verify it applied, against CODE: the rest floor is gone, block/rest containsRun checks remain.
if grep -q 'if len(rest) >= 2 && containsRun(chunkToks, block) && containsRun(chunkToks, rest) {' "$F"; then
	echo "MUTANT DID NOT APPLY: admitsBlockRelocation still imposes the rest floor" >&2
	exit 1
fi
if ! grep -q 'if containsRun(chunkToks, block) && containsRun(chunkToks, rest) {' "$F"; then
	echo "MUTANT DID NOT APPLY: admitsBlockRelocation does not fall back to the unbounded rest check" >&2
	exit 1
fi
