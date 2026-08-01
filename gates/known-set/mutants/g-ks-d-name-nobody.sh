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
# RE-ANCHORED 2026-08-01 (r43) AFTER KS-5 MOVED THE CLAUSE, AND IT SHED AN ANCHOR RATHER THAN GAINING ONE.
# `24GROUND-P8` composes the escaped id ONCE above the switch, as `named`, because BOTH recording branches
# may now name it; the clause reads `reason += "The chunk that keeps its place is " + named + " and this one
# is not shown."`. TWO CONSEQUENCES, and the second is the one worth writing down:
#
#   1. The mutation targets the same clause and the same arm. Substance unchanged.
#   2. THE `strconv` IMPORT SURGERY IS GONE, because it is no longer part of the defect. `named` is still
#      read by the PASS-1 branch's KS-5(b) clause, so removing this clause leaves the import used and the
#      tree compiling. `H-b41-2` says every anchor a mutation NEEDS must be pre-checked; it does not say a
#      mutant should keep an anchor it has stopped needing, and an unnecessary second substitution is one
#      more thing that can half-apply (`g-ks-a-silent-drop`). The single-reader case is now a ROT CHECK: if
#      `named` ever has one reader again, this mutation WOULD break the build for a reason that is not the
#      defect, and that must read as ROT rather than as a red gate.
#
# ONE ANCHOR, PRE-CHECKED ON THE SAME TEXT THE SUBSTITUTION USES (`H-b41-2`).
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-d-name-nobody: ${f} missing" >&2; exit 1; }

RE_CLAUSE='reason \+= "The chunk that keeps its place is " \+ named \+\n\t+" and this one is not shown\."'
if [ "$(RE="${RE_CLAUSE}" perl -0ne 'my $n = () = /$ENV{RE}/g; print "$n\n"' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: the survivor clause is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
# THE ESCAPED ID MUST HAVE A SECOND READER, or removing this clause leaves `named` unused, the tree does not
# compile, and a build failure reads as a defect the gate caught. That second reader is the pass-1 branch's
# KS-5(b) clause (24GROUND-P8). If it ever goes, this mutant needs its import surgery back — ROT, not red.
if [ "$(grep -cF '+ named +' "${f}")" != "2" ]; then
    echo "g-ks-d-name-nobody: the escaped survivor id does not have exactly two readers, so removing one" >&2
    echo "                    clause would break the build for a reason that is not the defect — ROTTED" >&2
    exit 1
fi

RE="${RE_CLAUSE}" \
perl -0pi -e 's/$ENV{RE}/reason += "The canonical chunk keeps its place and this one is not shown." \/\/ MUTANT g-ks-d-name-nobody/' "${f}"

grep -qF 'MUTANT g-ks-d-name-nobody' "${f}" || {
    echo "g-ks-d-name-nobody: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'The canonical chunk keeps its place and this one is not shown.' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: the anonymous clause was not written exactly once" >&2
    exit 1
fi
if [ "$(grep -cF 'The chunk that keeps its place is ' "${f}")" != "0" ]; then
    echo "g-ks-d-name-nobody: the naming clause survived — the substitution did not land" >&2
    exit 1
fi
# GUARD THE DIFF — AND HERE IT IS LOAD-BEARING TWICE OVER, because this mutant must red the ANTI-VACUITY arm
# and must not reach the others by accident. The reason must still be COMPOSED and still explain the
# collision: if the explanation went, this would be g-ks-c-empty-the-reason and it would red G-KS-c instead,
# certifying a property one gate over.
if ! grep -qF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}"; then
    echo "g-ks-d-name-nobody: over-applied — the collision reason was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'dropped = append(dropped, DroppedChunk{ID: c.ID, Reason: reason})' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: over-applied — the record no longer carries the composed reason" >&2
    exit 1
fi
# The RESOLUTION must survive: this mutant is about whether the record NAMES the survivor, never about
# whether the product resolved it correctly. That is g-ks-d-name-the-partner's question, and whether the
# claim it makes is TRUE is g-ks-e-walk-the-chain's — different arms, and one of them a different gate.
if [ "$(grep -cF 'survivor[i], survivorFound[i] = grounding.ResolveCitation(c.ID, kept)' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: over-applied — the resolution of the named survivor was disturbed" >&2
    exit 1
fi
# The ESCAPING must survive, or this would be g-ks-c-hand-roll-the-quoting and would red G-KS-c.
if [ "$(grep -cF 'strconv.Quote(survivor[i])' "${f}")" != "1" ]; then
    echo "g-ks-d-name-nobody: over-applied — the escaping of the named id was disturbed" >&2
    exit 1
fi
# The PASS-1 branch's own KS-5(b) clause must survive, or this would be g-ks-e-silence-the-pass-one-claim as
# well and would red an arm written for a different branch.
if ! grep -qF '", which this call did keep — a different chunk, not this one'"'"'s text."' "${f}"; then
    echo "g-ks-d-name-nobody: over-applied — the pass-1 branch's KS-5(b) clause was disturbed" >&2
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
