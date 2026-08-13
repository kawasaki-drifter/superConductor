#!/usr/bin/env sh
# MUTANT (G-PCC-a) — the assemblers stop closing the class set and serve the MODEL's own token as it stands.
# CONTRACT §6 item 1. This is `24GROUND-P13` itself, restored.
#
# THE STORY, AND IT IS THE ORIGINAL ONE. `envelope.Class` is a string type and `cmd/scd`'s `envClass` is a raw
# cast, so the class a claim wears is whatever the model wrote. Before the fix nothing on the served path
# asked whether that token was one of `docs/07` §4's four: `envelope.New` validates the ENVELOPE's class, and
# the lattice meet had already folded the unrecognised token down to `ungrounded` before it got there — so the
# envelope said `ungrounded` while the claim inside it said `Measured`. Deleting the two canonicalisation
# sites returns the product to exactly that state, and NOTHING ABOUT THE RESULT LOOKS WRONG: the answer is
# served, the envelope validates, every citation still resolves, and every gate that grades the veto in
# isolation stays green — which is how one capital letter walked past both the `24GROUND-P12` support veto and
# the `24GROUND-P1` uncited-measured downgrade for the whole of this arc.
#
# THE CITATION-SURVIVAL CLAUSE IS DELIBERATELY LEFT STANDING. `keptCitations` keeps its `!c.Class.Known()`
# refusal, so under this mutant the witness is served carrying the model's token but NO footnote. That is the
# point: a RED here attributes to THE CLASS THE PRODUCT SERVES and not to "citations stopped being checked" —
# the same construction `gvcv-a` uses to keep its own attribution clean. The citation half is
# `gpcc-b`/`gpcc-d`'s job, with its own mutants.
#
# Verified against CODE, never comments: the anchors are the two assignment statements with their punctuation,
# and the post-conditions assert both deletions landed AND that the citation-survival clause survived.
set -eu
a=services/agent/answer.go
r=services/agent/report.go
b=services/agent/backing.go

nans="$(grep -c 'class := closeClass(c.Class)' "${a}")"
nrep="$(grep -c 'class := closeClass(l.Class)' "${r}")"
nknown="$(grep -c 'if !c.Class.Known() {' "${b}")"
if [ "${nans}" -ne 1 ] || [ "${nrep}" -ne 1 ] || [ "${nknown}" -ne 1 ]; then
    echo "gpcc-a-restore-the-raw-class-cast: expected exactly one closeClass site in ${a} and one in ${r}," >&2
    echo "                                  and one class-recognition clause in ${b}; found ${nans}," >&2
    echo "                                  ${nrep} and ${nknown}. The closure has been reshaped —" >&2
    echo "                                  re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\tclass := closeClass\(c\.Class\)/\tclass := c.Class/' "${a}"
perl -pi -e 's/\tclass := closeClass\(l\.Class\)/\tclass := l.Class/' "${r}"

if grep -q 'closeClass(c.Class)' "${a}"; then
    echo "gpcc-a-restore-the-raw-class-cast: the answer assembler still closes the class set — mutation did" >&2
    echo "                                  not apply." >&2
    exit 1
fi
if grep -q 'closeClass(l.Class)' "${r}"; then
    echo "gpcc-a-restore-the-raw-class-cast: the report assembler still closes the class set — mutation did" >&2
    echo "                                  not apply." >&2
    exit 1
fi
if ! grep -q 'class := c.Class' "${a}"; then
    echo "gpcc-a-restore-the-raw-class-cast: the raw class cast is not in place in ${a}." >&2
    exit 1
fi
if ! grep -q 'if !c.Class.Known() {' "${b}"; then
    echo "gpcc-a-restore-the-raw-class-cast: the citation-survival clause was removed too. This mutant must" >&2
    echo "                                  leave it standing, or a RED cannot attribute to the class the" >&2
    echo "                                  product SERVES." >&2
    exit 1
fi
exit 0
