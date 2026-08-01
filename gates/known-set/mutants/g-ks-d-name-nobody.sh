#!/usr/bin/env sh
# MUTANT (G-KS-d, arm 2 — ANTI-VACUITY) — THE RECORD STOPS NAMING ANYBODY, AND EVERY OTHER PROPERTY IN THIS
# UNIT STAYS TRUE.
#
# The survivor clause keeps its sentence and loses its id: *"The canonical chunk keeps its place and this one
# is not shown."* The reason is still composed, still non-empty, still exactly ONE physical line, still
# describes the collision — so `G-KS-c` arm 1 (forgery) and arm 2 (attributability, which
# `ksDroppedNamesTheCollision` satisfies from `d.ID`) both stay GREEN, and so does arm 1 of this gate, which
# is a PROHIBITION and is discharged perfectly by naming nobody at all.
#
# THAT IS EXACTLY WHY ARM 2 EXISTS AND WHY THIS MUTANT IS THE ONE THAT PROVES IT. KS-4 says the id a record
# names as the surviving canonical must have survived; the cheapest possible discharge of any such rule is to
# stop making the claim, and here it costs the operator the only thing the record was for — WHICH of their
# documents to go looking at. `docs/00` §5: they cannot build software, so they cannot recover it.
#
# IT IS A REAL SHIPPABLE DEFECT AND NOT AN EXAM TRICK. Taking a corpus-controlled id out of a log line is
# what a privacy review asks for, and the sentence still reads correctly to whoever makes the change.
#
# THIS MUTANT ALSO CERTIFIES THE r42 REPAIR OF `ksdNames` (H-b42-1, third defect). Until r42 the helper read
# `d.ID` as a NAMING, and in arm 2's PAIR fixture `d.ID` is `[X]` — which CONTAINS `X`, the survivor — so
# arm 2 was satisfied THROUGH THE REFUSED CHUNK'S OWN ID. MEASURED, not reasoned, in a throwaway clone at
# `6a309916` with that one term put back:
#
#     this mutation applied, gate as repaired (r42)  --- FAIL   (the control: arm 2 bites)
#     this mutation applied, `d.ID` term restored     ok         VACUOUS
#     g-ks-c-empty-the-reason applied, term restored  ok         VACUOUS — an EMPTY Reason passed arm 2
#     g-ks-c-empty-the-reason applied, gate as r42   --- FAIL
#
# The anti-vacuity arm was itself vacuous, in the exact way it was written to forbid one field over, and
# nothing in the round that authored it could see that — because a gate with no mutant is a claim.
#
# TWO ANCHORS, BOTH PRE-CHECKED (`H-b41-2`). The `strconv` import cannot stay once its only use goes.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-d-name-nobody: ${f} missing" >&2; exit 1; }

RE_CLAUSE='reason \+= "The chunk that keeps its place is " \+ strconv\.Quote\(survivor\[i\]\) \+\n\t+" and this one is not shown\."'
if [ "$(RE="${RE_CLAUSE}" perl -0ne 'my $n = () = /$ENV{RE}/g; print "$n\n"' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: the survivor clause is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF '	"strconv"' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: the strconv import is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cF 'strconv.' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: strconv has more than one use — this mutant would leave the tree uncompilable" >&2
    echo "                    for a reason that is not the defect — ROTTED" >&2
    exit 1
fi

RE="${RE_CLAUSE}" \
perl -0pi -e 's/$ENV{RE}/reason += "The canonical chunk keeps its place and this one is not shown." \/\/ MUTANT g-ks-d-name-nobody/' "${f}"
BEFORE='	"strconv"
' \
AFTER='' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-ks-d-name-nobody' "${f}" || {
    echo "g-ks-d-name-nobody: marker absent" >&2; exit 1; }
# BOTH SUBSTITUTIONS LANDED — the half-application that rotted g-ks-a-silent-drop, checked on both halves.
if [ "$(grep -cF 'The canonical chunk keeps its place and this one is not shown.' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: the anonymous clause was not written exactly once" >&2
    exit 1
fi
if [ "$(grep -cF 'The chunk that keeps its place is ' "${f}")" != "0" ]; then
    echo "g-ks-d-name-nobody: the naming clause survived — substitution 1 did not land" >&2
    exit 1
fi
if [ "$(grep -cF '"strconv"' "${f}")" != "0" ]; then
    echo "g-ks-d-name-nobody: the strconv import survived — substitution 2 did not land" >&2
    exit 1
fi
# GUARD THE DIFF — AND HERE IT IS LOAD-BEARING TWICE OVER, because this mutant must red arm 2 and NOTHING
# ELSE. The reason must still be COMPOSED and still explain the collision: if the explanation went, this
# would be g-ks-c-empty-the-reason and it would red G-KS-c instead, certifying a property one gate over.
if ! grep -qF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}"; then
    echo "g-ks-d-name-nobody: over-applied — the collision reason was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'dropped = append(dropped, DroppedChunk{ID: c.ID, Reason: reason})' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: over-applied — the record no longer carries the composed reason" >&2
    exit 1
fi
# The WALK must survive: this mutant is about whether the record NAMES the survivor, never about whether the
# product resolved it correctly. That is g-ks-d-name-the-partner's question and it is a different arm.
if [ "$(grep -cF 'survivingCanonical(canonicalOf[i], derivedFrom, shown)' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: over-applied — the survivor walk was disturbed" >&2
    exit 1
fi
# The DECISION must be untouched: this mutant is about the record's content alone.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-d-name-nobody: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-d-name-nobody: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
