#!/usr/bin/env sh
# MUTANT (G-KS-c, arm 2 — ANTI-VACUITY) — THE REFUSAL IS RECORDED WITH NOTHING IN IT.
#
# The collision branch still decides, still composes its explanation, still appends a `DroppedChunk`, still
# carries the refused id — and stores an EMPTY reason. The slice is non-empty, the count is right,
# `len(known) + len(dropped)` still adds up, and the operator is told that something went and nothing about
# why or what it collided with.
#
# THIS IS THE MUTANT ARM 2 EXISTS FOR, AND THE DEFECT IT MODELS IS A FIX FOR ARM 1. `24GROUND-P6` is about
# what the corpus can write into `Reason`; deleting `Reason` satisfies that perfectly and destroys KS-1(a)'s
# recording channel on the way — "the builder DECIDES AND RECORDS it", the half of KS-1 that makes the other
# half honest (`docs/00` §5: the operator cannot build software). Without arm 2, `G-KS-c` would be a gate
# that can be greened by removing the thing the previous row was built to add, which is the shape `docs/04`
# calls a never-fired mechanism — here wearing a struct.
#
# RE-ANCHORED 2026-08-01 (r42) AFTER KS-4 ROTTED IT, AND THE RE-ANCHORING MADE IT A BETTER MUTANT.
#
# As authored it matched the reason as ONE composite string literal inside the struct, and deleted the
# `strconv` import along with it. KS-4 (`24GROUND-P7`) needed a BRANCH — the keeper is named, or the refusal
# to claim is stated — so the reason is now composed ABOVE the literal and that regex matches nothing. b42
# reported the rot, did not repair it, and did not reshape the product to keep this file's greps happy: that
# is the rule working, because mutants are gates and the builder does not write gates.
#
# The repair takes the anchor to the APPEND SITE, which is where the record's content actually enters the
# world, and that costs ONE anchor instead of two: the composition survives, so `strconv` is still used and
# the import stays. `H-b41-2`'s lesson — a two-anchor mutation whose second half is optional-looking Go
# half-applies SILENTLY — is best paid by not needing the second anchor. It is also a better model of the
# real defect: a refactor that rebuilds a struct literal and forgets to carry the composed string is a thing
# that ships; deleting an import is not.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-c-empty-the-reason: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE SUBSTITUTION ANCHORS ON, AND THERE IS ONE OF EACH.
if [ "$(grep -cF 'dropped = append(dropped, DroppedChunk{ID: c.ID, Reason: reason})' "${f}")" != "1" ]; then
    echo "g-ks-c-empty-the-reason: the collision record's append is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
# The thing being severed must exist as a COMPOSED string, or this mutant is emptying something else.
if ! grep -qF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}"; then
    echo "g-ks-c-empty-the-reason: the collision reason is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='dropped = append(dropped, DroppedChunk{ID: c.ID, Reason: reason})' \
AFTER='dropped = append(dropped, DroppedChunk{ID: c.ID, Reason: ""}) // MUTANT g-ks-c-empty-the-reason: refused, recorded, unexplained
			_ = reason' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-c-empty-the-reason' "${f}" || {
    echo "g-ks-c-empty-the-reason: marker absent" >&2; exit 1; }
# THE SUBSTITUTION LANDED WHERE IT WAS AIMED.
if [ "$(grep -cF 'DroppedChunk{ID: c.ID, Reason: ""})' "${f}")" != "1" ]; then
    echo "g-ks-c-empty-the-reason: the empty reason was not written exactly once" >&2
    exit 1
fi
if [ "$(grep -cF 'DroppedChunk{ID: c.ID, Reason: reason})' "${f}")" != "0" ]; then
    echo "g-ks-c-empty-the-reason: the composed reason still reaches the record — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF. The RECORD ITSELF must survive — the chunk is still appended to `dropped` and still
# carries its own id. If the append went, this would be g-ks-a-silent-drop under another name and it would
# certify the recording channel's EXISTENCE rather than its CONTENT, which is the distinction arm 2 draws.
if [ "$(grep -cF 'dropped = append(dropped, DroppedChunk{' "${f}")" != "2" ]; then
    echo "g-ks-c-empty-the-reason: over-applied — a recording branch was disturbed" >&2
    exit 1
fi
if ! grep -qF 'the guard did not admit this chunk for the model context' "${f}"; then
    echo "g-ks-c-empty-the-reason: over-applied — pass 1's refusal record was disturbed" >&2
    exit 1
fi
# The COMPOSITION must survive untouched. This mutant severs the record from its explanation; if it deleted
# the explanation instead it would be modelling a different defect from the one arm 2 names, and it would
# stop being distinguishable from g-ks-d-name-nobody one clause over.
if ! grep -qF 'The chunk that keeps its place is ' "${f}"; then
    echo "g-ks-c-empty-the-reason: over-applied — the survivor clause was disturbed" >&2
    exit 1
fi
# The DECISION must be untouched: this mutant is about the record's content alone.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-c-empty-the-reason: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-c-empty-the-reason: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
