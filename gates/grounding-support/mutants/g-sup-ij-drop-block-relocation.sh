#!/usr/bin/env sh
# CERTIFYING MUTANT for gates/grounding-support (G-SUP-i, G-SUP-j) — owed at ACCEPTANCE (CONTRACT.md §7,
# SUP-2 amendment, 24GROUND-P37).
#
# ISOLATES admitsBlockRelocation, condition (3)'s SUP-2 fallback (support.go:2286,2994). Delete the call so
# condition (3) is decided by the ordinary bigram check ALONE, exactly as it was before this amendment. The
# ordinary check fails both G-SUP-i (genitive_alternation_pressure) and G-SUP-j (genitive_alternation_output)
# — that is the whole reason SUP-2 was authored — so both go backs=false against want=true, and TestGSUP goes
# RED. It was GREEN before (CONTRACT.md §6, "at HEAD (2026-09-21)").
#
# G-SUP-k (relation_inversion_with_numeric_value) is UNAFFECTED: it already fails the ordinary bigram check
# for its own, unrelated reason (a true two-entity inversion), so removing the fallback changes nothing for
# it — it stays backs=false=want, proving this mutant reds exactly the two arms the discriminator guards and
# nothing adjacent (docs/04).
#
# Anchored on the call site itself (the fallback being consulted), not a comment.
set -eu

F="api/grounding/support.go"

if ! grep -q 'if !orderOK && !admitsBlockRelocation(chunkToks, claimToks) {' "$F"; then
	echo "MUTANT PRECONDITION FAILED: expected call site not found verbatim in $F" >&2
	exit 1
fi

perl -pi -e 's/if !orderOK && !admitsBlockRelocation\(chunkToks, claimToks\) \{/if !orderOK {/' "$F"

# Verify it applied, against CODE: the fallback call is gone from the condition, the function itself remains
# (unused-function is not a Go compile error since it is still referenced by its own doc comment's callers
# elsewhere -- actually it becomes unreferenced; guard for that too).
if grep -q 'admitsBlockRelocation(chunkToks, claimToks)' "$F"; then
	echo "MUTANT DID NOT APPLY: condition (3) still consults admitsBlockRelocation" >&2
	exit 1
fi
if ! grep -q 'if !orderOK {' "$F"; then
	echo "MUTANT DID NOT APPLY: condition (3) does not fall back to the bare adjacency check" >&2
	exit 1
fi
