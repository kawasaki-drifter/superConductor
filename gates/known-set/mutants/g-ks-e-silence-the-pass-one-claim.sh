#!/usr/bin/env sh
# MUTANT (G-KS-e, arm 4 — THE PASS-1 REFUSAL BRANCH) — THE CHUNK THE SCREEN REFUSED IS NOT TOLD WHERE A
# CITATION OF ITS ID NOW LANDS.
#
# The KS-5(b) clause is deleted from the pass-1 recording branch. The refusal is still RECORDED, the reason
# is still composed, still one line, still non-empty, still attributes — everything KS-1(a), KS-3 and KS-4
# ask for is untouched. What goes is the one sentence that tells the operator their id has been quietly
# re-pointed: *"A citation of this id designates "X", which this call did keep — a different chunk, not this
# one's text."*
#
# THIS IS THE BUILDER'S OWN HOLE, MEASURED BY THE BUILDER AGAINST ITS OWN WORK (`H-b43-1`). b43 implemented
# KS-5's second direction on BOTH recording branches because §3d quantifies over refusal RECORDS, then
# deleted it from the pass-1 branch in a throwaway clone and reported the result rather than banking it:
#
#     the whole known-set unit, with KS-5(b) removed from the pass-1 branch
#     ok  superconductor/gates/known-set   0.535s          <-- ALL SIX GATES GREEN
#
# AN OBLIGATION IMPLEMENTED AGAINST CONTRACT TEXT RATHER THAN AGAINST A RED IS OBSERVED BY NOTHING, and the
# next refactor removes it for free. Every fixture in this unit before r43 refused through the COLLISION
# rule, so the other branch of the switch was asserted by no arm anywhere — r41's law at the level of the
# BRANCH. Arm 4 exists because of this measurement; this mutant is arm 4 paying it back.
#
# IT IS A REAL SHIPPABLE DEFECT AND NOT AN EXAM TRICK. The clause is three lines long, it is the newest thing
# in the file, and it reads as belt-and-braces on a branch whose reason already says "the guard did not admit
# this chunk". Deleting it is what a reviewer asks for when the log line is too long. The harm is the one
# `docs/00` §5 puts at the top: the operator is debugging a retrieval, is told their chunk was refused, and is
# NOT told that a citation of that id now designates somebody else's chunk entirely.
#
# THE FIXTURE IT REDS IS ONE FIELD DIFFERENT FROM ARM 2's. Plant `[X]` beside `X` with an instruction-override
# payload in its TEXT: `Screen` refuses it, so `[X]` never reaches pass 2 at all, while
# `ResolveCitation("[X]", known)` goes on designating `X` — the resolver reads the STRING and knows nothing
# about why a chunk was refused.
#
# ONE ANCHOR. Removing the clause leaves `named` read by the collision branch, so the `strconv` import stays
# used and there is no second substitution to half-apply.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-e-silence-the-pass-one-claim: ${f} missing" >&2; exit 1; }

RE_CLAUSE='\t\t\tif survivorFound\[i\] \{\n\t\t\t\treason \+= "\. A citation of this id designates " \+ named \+ ", which this call did keep — a different chunk, not this one'"'"'s text\."\n\t\t\t\}\n'
if [ "$(RE="${RE_CLAUSE}" perl -0ne 'my $n = () = /$ENV{RE}/g; print "$n\n"' "${f}")" != "1" ]; then
    echo "g-ks-e-silence-the-pass-one-claim: the pass-1 KS-5(b) clause is not where this mutant expects it" >&2
    echo "                                   — ROTTED" >&2
    exit 1
fi
# THE ESCAPED ID MUST HAVE A SECOND READER, or removing this clause leaves `named` unused and the tree fails
# to build for a reason that is not the defect. That second reader is the COLLISION branch's survivor clause.
if [ "$(grep -cF '+ named +' "${f}")" != "2" ]; then
    echo "g-ks-e-silence-the-pass-one-claim: the escaped survivor id does not have exactly two readers, so" >&2
    echo "                                   removing one clause would break the build — ROTTED" >&2
    exit 1
fi

RE="${RE_CLAUSE}" \
perl -0pi -e 's/$ENV{RE}/\t\t\t\/\/ MUTANT g-ks-e-silence-the-pass-one-claim\n/' "${f}"

grep -qF 'MUTANT g-ks-e-silence-the-pass-one-claim' "${f}" || {
    echo "g-ks-e-silence-the-pass-one-claim: marker absent" >&2; exit 1; }
# THE SUBSTITUTION LANDED WHERE IT WAS AIMED, AND ONLY THERE.
if grep -qF 'A citation of this id designates ' "${f}"; then
    echo "g-ks-e-silence-the-pass-one-claim: the pass-1 claim survived — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF '+ named +' "${f}")" != "1" ]; then
    echo "g-ks-e-silence-the-pass-one-claim: the escaped id no longer has exactly one reader — the mutation" >&2
    echo "                                   removed more or less than the clause it aimed at" >&2
    exit 1
fi
# GUARD THE DIFF. THE REFUSAL MUST STILL BE RECORDED AND MUST STILL ATTRIBUTE — if the record itself went,
# this would be a KS-1(a) defect and would red G-KS-a, certifying a property three gates over.
if ! grep -qF 'reason := "the guard did not admit this chunk for the model context' "${f}"; then
    echo "g-ks-e-silence-the-pass-one-claim: over-applied — the pass-1 reason was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'dropped = append(dropped, DroppedChunk{' "${f}")" != "2" ]; then
    echo "g-ks-e-silence-the-pass-one-claim: over-applied — a recording branch was disturbed" >&2
    exit 1
fi
# The COLLISION branch must be entirely untouched, or the red would be arm 1's, arm 2's or arm 3's and this
# mutant would certify a branch it never reached.
if [ "$(grep -cF 'reason += "The chunk that keeps its place is " + named +' "${f}")" != "1" ]; then
    echo "g-ks-e-silence-the-pass-one-claim: over-applied — the collision branch's survivor clause was" >&2
    echo "                                   disturbed" >&2
    exit 1
fi
if ! grep -qF 'collision inside the known-set (24GROUND-P4, KS-1)' "${f}"; then
    echo "g-ks-e-silence-the-pass-one-claim: over-applied — the collision reason was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'survivor[i], survivorFound[i] = grounding.ResolveCitation(c.ID, kept)' "${f}")" != "1" ]; then
    echo "g-ks-e-silence-the-pass-one-claim: over-applied — the resolution was disturbed" >&2
    exit 1
fi
# The PARTITION must be untouched: this mutant is about what a record SAYS, never about who is admitted.
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-e-silence-the-pass-one-claim: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
if ! grep -qF 'case !admitted[i].ok:' "${f}"; then
    echo "g-ks-e-silence-the-pass-one-claim: over-applied — the pass-1 branch of the switch was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-e-silence-the-pass-one-claim: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
