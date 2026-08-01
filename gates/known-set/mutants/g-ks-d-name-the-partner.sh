#!/usr/bin/env sh
# MUTANT (G-KS-d, arm 1 — THE FINDING) — THE RECORD NAMES THE CHUNK THIS ONE COLLIDED WITH, NOT THE CHUNK
# THAT KEPT ITS PLACE.
#
# `canonicalOf[i]` — the FIRST pass-1 label `i` derives from — is reported as the survivor instead of asking
# the resolver. That is `24GROUND-P7` restored EXACTLY: pass 1's labels still hold the chunks pass 2 is about
# to drop, so over the chain {X, [X], [[X]]} the record for `[[X]]` says the chunk that keeps its place is
# `[X]` — on the line below the record saying `[X]` went too. Both claims false, and `X`, which really did
# survive, is named nowhere.
#
# THIS IS THE DEFECT AS IT SHIPPED, NOT A CARICATURE OF IT. `canonicalOf[i]` is what the product named at
# `2a0c634a`, in a tree where every gate in this unit was green and thirteen certified mutants were blind to
# it — because no arm anywhere assembled a CHAIN, and because a reason that EXISTS, is ONE LINE and NAMES
# SOMETHING was all any arm asked for. It is also the shape a later refactor reaches for: the resolver call
# looks like an indirection over a value that is already sitting there in an array.
#
# RE-ANCHORED 2026-08-01 (r43), AND THE ROT WAS PREDICTED BY THE BUILDER BEFORE IT EDITED. `24GROUND-P8`
# deleted the walk this mutant used to skip — `survivingCanonical` answered the wrong question, so the fix
# was a DELETION and no fix for that row could have left the anchor standing. THE DEFECT IS UNCHANGED IN
# SUBSTANCE and is now one line rather than a skipped call: where the product asks
# `grounding.ResolveCitation(c.ID, kept)` — what a citation of THIS id designates — the mutation answers with
# the collision partner instead. `canonicalOf[i] = other` still exists for the second pre-check to anchor on,
# which is what keeps this the HISTORICAL defect rather than an invented one.
#
# ONE ANCHOR (`H-b41-2`). `_ = c` rides along because `c` is the range variable whose only remaining reader
# is the call being replaced, and a "declared and not used" compile error would read as ROT rather than as a
# defect — the same trap that made this file's neighbour delete an import. It changes nothing observable; the
# assertions below prove the mutation is the naming and nothing else.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-d-name-the-partner: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE SUBSTITUTION ANCHORS ON, AND THERE IS ONE OF EACH.
if [ "$(grep -cF 'survivor[i], survivorFound[i] = grounding.ResolveCitation(c.ID, kept)' "${f}")" != "1" ]; then
    echo "g-ks-d-name-the-partner: the survivor resolution is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
# The id this mutation names instead must still be the one the OLD code named, or the mutation is not the
# historical defect and this mutant would certify a property nobody chose.
if [ "$(grep -cF 'canonicalOf[i] = other' "${f}")" != "1" ]; then
    echo "g-ks-d-name-the-partner: the sweep that records the collision partner is not where this mutant" >&2
    echo "                         expects it — ROTTED" >&2
    exit 1
fi

BEFORE='survivor[i], survivorFound[i] = grounding.ResolveCitation(c.ID, kept)' \
AFTER='_ = c // MUTANT g-ks-d-name-the-partner: the collision partner is named as the keeper
		survivor[i], survivorFound[i] = canonicalOf[i], canonicalOf[i] != ""' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-d-name-the-partner' "${f}" || {
    echo "g-ks-d-name-the-partner: marker absent" >&2; exit 1; }
# THE SUBSTITUTION LANDED WHERE IT WAS AIMED.
if [ "$(grep -cF 'survivor[i], survivorFound[i] = canonicalOf[i], canonicalOf[i] != ""' "${f}")" != "1" ]; then
    echo "g-ks-d-name-the-partner: the partner naming was not written exactly once" >&2
    exit 1
fi
if [ "$(grep -cF 'grounding.ResolveCitation(c.ID, kept)' "${f}")" != "0" ]; then
    echo "g-ks-d-name-the-partner: the resolver is still asked — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF, AND THIS ONE IS THE WHOLE POINT OF THE MUTANT. The RECORD must still be composed, still
# name AN id, still be ONE line and still be ESCAPED — everything KS-1(a), KS-3 and G-KS-c ask for stays
# true under this mutation. What changes is only WHICH id is named, which is the one thing this unit's
# thirteen prior mutants could not observe.
if ! grep -qF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}"; then
    echo "g-ks-d-name-the-partner: over-applied — the collision reason was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'strconv.Quote(survivor[i])' "${f}")" != "1" ]; then
    echo "g-ks-d-name-the-partner: over-applied — the escaping of the named id was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'dropped = append(dropped, DroppedChunk{' "${f}")" != "2" ]; then
    echo "g-ks-d-name-the-partner: over-applied — a recording branch was disturbed" >&2
    exit 1
fi
# The DECISION must be untouched: this mutant is about the record's CLAIM alone, and if it moved a chunk
# from one side of the partition to the other it would red G-KS-a instead and re-litigate H-b40-2.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-d-name-the-partner: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
if ! grep -qF 'case derived[i]:' "${f}"; then
    echo "g-ks-d-name-the-partner: over-applied — the drop branch was disturbed" >&2
    exit 1
fi
# The PARTITION the record is checked against must be untouched, or a disagreement between `kept` and the
# switch would red G-KS-e for a reason that is not this mutation. That is g-ks-e-keep-the-dropped-in-kept.
if [ "$(grep -cF 'if shown(label) {' "${f}")" != "1" ]; then
    echo "g-ks-d-name-the-partner: over-applied — the projection of the known-set was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-d-name-the-partner: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
