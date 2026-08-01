#!/usr/bin/env sh
# MUTANT (G-KS-c, arm 2 — ANTI-VACUITY) — THE REFUSAL IS RECORDED WITH NOTHING IN IT.
#
# The collision branch still appends a `DroppedChunk`, still carries the refused id, and gives an EMPTY
# reason. The slice is non-empty, the count is right, `len(known) + len(dropped)` still adds up — and the
# operator is told that something went and nothing about why or what it collided with.
#
# THIS IS THE MUTANT ARM 2 EXISTS FOR, AND THE DEFECT IT MODELS IS A FIX FOR ARM 1. `24GROUND-P6` is about
# what the corpus can write into `Reason`; deleting `Reason` satisfies that perfectly and destroys KS-1(a)'s
# recording channel on the way — "the builder DECIDES AND RECORDS it", the half of KS-1 that makes the other
# half honest (`docs/00` §5: the operator cannot build software). Without arm 2, `G-KS-c` would be a gate
# that can be greened by removing the thing the previous row was built to add, which is the shape `docs/04`
# calls a never-fired mechanism — here wearing a struct.
#
# TWO ANCHORS, BOTH PRE-CHECKED (`H-b41-2`). The `strconv` import cannot stay once its only use goes.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-c-empty-the-reason: ${f} missing" >&2; exit 1; }

# The reason is a multi-line concatenation, so the anchor is a regex — and the ROT check runs THE SAME
# REGEX, not a grep for some other part of the same statement. That mismatch is exactly what let
# g-ks-a-silent-drop half-apply with both of its declared pre-checks passing.
RE_REASON='Reason: "collision inside the known-set \(24GROUND-P4, KS-1\).*?not shown\.",'
if [ "$(RE="${RE_REASON}" perl -0ne 'my $n = () = /$ENV{RE}/gs; print "$n\n"' "${f}")" != "1" ]; then
    echo "g-ks-c-empty-the-reason: the collision reason is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	"strconv"' "${f}")" != "1" ]; then
    echo "g-ks-c-empty-the-reason: the strconv import is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

RE="${RE_REASON}" \
perl -0pi -e 's/$ENV{RE}/Reason: "", \/\/ MUTANT g-ks-c-empty-the-reason: refused, recorded, unexplained/s' "${f}"
BEFORE='	"strconv"
' \
AFTER='' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-c-empty-the-reason' "${f}" || {
    echo "g-ks-c-empty-the-reason: marker absent" >&2; exit 1; }
# BOTH SUBSTITUTIONS LANDED.
if [ "$(grep -cF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}")" != "0" ]; then
    echo "g-ks-c-empty-the-reason: the collision reason survived — substitution 1 did not land" >&2
    exit 1
fi
if [ "$(grep -cF '"strconv"' "${f}")" != "0" ]; then
    echo "g-ks-c-empty-the-reason: the strconv import survived — substitution 2 did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'Reason: "",' "${f}")" != "1" ]; then
    echo "g-ks-c-empty-the-reason: the empty reason was not written exactly once" >&2
    exit 1
fi
# GUARD THE DIFF. The RECORD ITSELF must survive — the chunk is still appended to `dropped` and still
# carries its own id. If the append went, this would be g-ks-a-silent-drop under another name and it would
# certify the recording channel's existence rather than its CONTENT, which is the distinction arm 2 draws.
if [ "$(grep -cF 'dropped = append(dropped, DroppedChunk{' "${f}")" != "2" ]; then
    echo "g-ks-c-empty-the-reason: over-applied — a recording branch was disturbed" >&2
    exit 1
fi
if ! grep -qF 'the guard did not admit this chunk for the model context' "${f}"; then
    echo "g-ks-c-empty-the-reason: over-applied — pass 1's refusal record was disturbed" >&2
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
