#!/usr/bin/env sh
# MUTANT (G-KS-a, arm 1) — THE COLLISION IS REFUSED CORRECTLY AND NOTHING SAYS SO. The drop branch keeps its
# decision and loses its record: the chunk simply never reaches the model and `dropped` stays empty.
#
# This is the half of KS-1(a) that is easiest to lose in a refactor and impossible to notice from the outside
# — the answer of record is IDENTICAL either way, because the victim grounds in both. What changes is that a
# corpus chunk silently never reaches the model, which is how an operator ends up debugging a retrieval they
# cannot see; `docs/00` §5 says they cannot build software, and known_set.go's own fix comment calls this
# channel "the half of KS-1 that makes the other half honest". A slice nobody appends to is docs/04's
# never-fired shape, and the contract named the risk as `H-ks-3` before the code existed.
#
# RE-ANCHORED 2026-08-01 (r41) AFTER IT ROTTED, AND THE RE-ANCHORING IS THE POINT (`H-b41-2`).
#
# As authored it took TWO anchors: `case derived[i]:` for an `if false {`, and the reason string's LAST THREE
# LINES for the closing brace. The KS-3 fix (`24GROUND-P6`) rewrote that suffix. Its two declared ROT
# pre-checks anchored on the branch head and on the reason's PREFIX — both of which KS-3 deliberately left
# alone — so BOTH PASSED, the first substitution landed, the second silently did not, and every self-check
# this file declares about its own application passed ON A HALF-APPLIED MUTATION. Only the trailing
# `go build` caught it, and only because an unbalanced brace cannot compile. A two-anchor mutation whose
# second half happens to be optional-looking Go half-applies SILENTLY, and a half-applied mutant is a mutant
# certifying a property nobody chose.
#
# THE REPAIR IS NOT "ADD A SECOND PRE-CHECK". It is to make the mutation take ONE anchor, so that the class
# of defect cannot recur here at all: a `var dropped []DroppedChunk` shadowing the accumulator inside the
# case clause's own scope. The record is still built, still correct, and goes nowhere. That is also a better
# mutant on its own terms — a shadowed accumulator is a real bug a real refactor ships, where `if false {`
# is a thing only an exam writes.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-a-silent-drop: ${f} missing" >&2; exit 1; }

# THE ROT PRE-CHECK ANCHORS ON THE SAME TEXT THE MUTATION ANCHORS ON, AND THERE IS ONLY ONE OF EACH.
if [ "$(grep -cF 'case derived[i]:' "${f}")" != "1" ]; then
    echo "g-ks-a-silent-drop: the drop branch is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
# The accumulator this shadows must exist, be spelled this way, and be declared OUTSIDE the switch — if the
# type or the name moved, the shadow would compile as something else or not at all.
if [ "$(grep -cF 'var dropped []DroppedChunk' "${f}")" != "1" ]; then
    echo "g-ks-a-silent-drop: the dropped accumulator is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='case derived[i]:' \
AFTER='case derived[i]:
			// MUTANT g-ks-a-silent-drop: the refusal is decided, recorded, and thrown away.
			var dropped []DroppedChunk' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-a-silent-drop' "${f}" || { echo "g-ks-a-silent-drop: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'MUTANT g-ks-a-silent-drop' "${f}")" != "1" ]; then
    echo "g-ks-a-silent-drop: the marker was not written exactly once" >&2
    exit 1
fi
# THE MUTATION LANDED WHERE IT WAS AIMED: two declarations of the accumulator now, the outer one and the
# shadow. One means the substitution did not apply; three means it applied somewhere it should not have.
if [ "$(grep -cF 'var dropped []DroppedChunk' "${f}")" != "2" ]; then
    echo "g-ks-a-silent-drop: the shadow declaration was not written exactly once — the mutation did not" >&2
    echo "                    land, and this is the half-application that rotted this file once already" >&2
    exit 1
fi
# GUARD THE DIFF: the DECISION must survive — only the RECORD goes. If the drop itself were disabled this
# would be g-ks-a-admit-collision wearing another name, and it would red a different arm for another reason.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-a-silent-drop: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
# The per-chunk refusal record must also survive: this mutant is about the COLLISION reason alone.
if ! grep -qF 'the guard did not admit this chunk for the model context' "${f}"; then
    echo "g-ks-a-silent-drop: over-applied — pass 1's refusal record was disturbed" >&2
    exit 1
fi
# And the collision reason itself must still be COMPOSED — the record is built and discarded, not deleted.
if ! grep -qF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}"; then
    echo "g-ks-a-silent-drop: over-applied — the collision reason was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-a-silent-drop: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
