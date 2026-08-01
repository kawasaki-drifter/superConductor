#!/usr/bin/env sh
# MUTANT (G-KS-f, first half — KS-6) — THE CHUNK IS SHOWN TO THE MODEL AND RECORDED AS REFUSED, IN THE SAME
# CALL.
#
# The collision branch keeps its decision, keeps its record, and ALSO writes the chunk's line into the model
# context. The operator is told the chunk was not shown. It was.
#
# THIS IS NOT A SHAPE ONLY AN EXAM WOULD WRITE — IT IS THE DEFECT THE BUILDER MEASURED AND REVERTED.
# `H-b42-4`: b42's first cut at KS-4 built `known` and `context` in one loop and composed the records in a
# second, so the partition was stated twice and a defect at either statement produced exactly this state.
# It passed every test in the tree, and ALL SIXTEEN ARMS OF THIS UNIT STAYED GREEN over it. Today the state
# is unreachable through one switch — this mutant is what makes "unreachable by construction" an observation
# instead of an argument, and `24GROUND-P4` is this unit's own record of what that argument is worth.
#
# EVERY OTHER OBLIGATION SURVIVES THE MUTATION, WHICH IS THE POINT. The refusal is still recorded (KS-1a),
# still unforgeable (KS-3), still names the chunk that really survived (KS-4) and still makes a true claim
# about it (KS-5). The record is nonetheless a lie, in the one direction none of them look.
#
# ONE ANCHOR (`H-b41-2`), and it is the branch head every mutant in this unit already shares.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-f-show-and-refuse: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE SUBSTITUTION ANCHORS ON, AND THERE IS ONE OF EACH.
if [ "$(grep -cF 'case derived[i]:' "${f}")" != "1" ]; then
    echo "g-ks-f-show-and-refuse: the drop branch is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
# The context write this copies must exist and be spelled this way in the admitting branch, or the mutation
# would be showing something other than what the product shows.
if [ "$(grep -cF 'context.WriteString(admitted[i].line)' "${f}")" != "1" ]; then
    echo "g-ks-f-show-and-refuse: the context write is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='case derived[i]:' \
AFTER='case derived[i]:
			// MUTANT g-ks-f-show-and-refuse: refused in the record, shown to the model.
			context.WriteString(admitted[i].line)
			context.WriteString("\n")' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-f-show-and-refuse' "${f}" || {
    echo "g-ks-f-show-and-refuse: marker absent" >&2; exit 1; }
# THE MUTATION LANDED WHERE IT WAS AIMED: two context writes now, the admitting branch's and the copy.
if [ "$(grep -cF 'context.WriteString(admitted[i].line)' "${f}")" != "2" ]; then
    echo "g-ks-f-show-and-refuse: the context write was not copied exactly once — the mutation did not land" >&2
    exit 1
fi
# GUARD THE DIFF: the RECORD must survive, or this is g-ks-a-admit-collision wearing another name and it
# certifies KS-1(a) instead of its dual.
if [ "$(grep -cF 'dropped = append(dropped, DroppedChunk{' "${f}")" != "2" ]; then
    echo "g-ks-f-show-and-refuse: over-applied — a recording branch was disturbed" >&2
    exit 1
fi
if ! grep -qF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}"; then
    echo "g-ks-f-show-and-refuse: over-applied — the collision reason was disturbed" >&2
    exit 1
fi
# The DECISION must be untouched, and so must the known-set: this mutant adds a SHOWING, nothing else. If
# `known` gained the label too, the chunk would be admitted outright and G-KS-a would judge it.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-f-show-and-refuse: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'known[admitted[i].label] = true' "${f}")" != "1" ]; then
    echo "g-ks-f-show-and-refuse: over-applied — the known-set is written in more than one place" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-f-show-and-refuse: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
