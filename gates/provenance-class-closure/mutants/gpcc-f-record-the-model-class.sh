#!/usr/bin/env sh
# MUTANT (G-PCC-f) — close the set AT THE WIRE instead of at the assembly. The SSE envelope the operator
# watches is clean; the append-only record they audit carries the model's own token forever. CONTRACT §6
# item 4.
#
# THE STORY, AND IT IS THE SHAPE `24GROUND-P13` ACTUALLY MEASURED. Prover pass 152's chain reads
# `3. WIRE class="Measured"` / `4. RECORD class="ungrounded" body=[{…"Class":"Measured"}]` — three surfaces
# that disagreed with each other. The obvious repair is the one nearest the symptom: the wire is where the
# bad token was SEEN, so canonicalise in the wire mapper. Everything the operator can watch goes clean
# immediately. What is left behind is the surface they cannot watch: `docs/01` makes the record *"the memory
# and the audit trail at once"*, `docs/00` §5's operator has no terminal, and a class the product never
# recognised is now written into the row they review — the fabrication outliving the response that carried
# it, invisible to any gate that reads only the SSE envelope. This is the single most likely wrong fix for
# this finding, which is what makes it the right mutant.
#
# WHY THE OTHER ARMS STAY GREEN, AND WHY THAT IS THE POINT. The wire mapper repairs the served class, so
# `G-PCC-a` and `-b` see a canonical envelope; `keptCitations` still drops the footnote, so the witness is
# still uncited; the report assembler is untouched, so `-d` and `-e` are unmoved. `G-PCC-f` is the ONLY arm
# in the tree that reads what was recorded rather than what was served, and under this mutant it is the only
# thing standing between the operator and a permanent lie.
#
# THE ASSEMBLER'S CITATION RULE IS LEFT STANDING and asserted after the mutation, so a RED attributes to the
# RECORDED class and not to a citation regression.
#
# Verified against CODE, never comments: the anchors are the assembler's assignment and the wire mapper's
# construction, both with punctuation; the post-conditions assert the assembly no longer closes the set, the
# wire now does, and the citation-survival clause survived.
set -eu
a=services/agent/answer.go
v=cmd/scd/verbs.go
b=services/agent/backing.go

nans="$(grep -c 'class := closeClass(c.Class)' "${a}")"
nwire="$(grep -c 'out\[i\] = wireClaim{Text: c.Text, Citations: cites, Class: string(c.Class)}' "${v}")"
nimport="$(grep -c '"superconductor/api/envelope"' "${v}")"
nknown="$(grep -c 'if !c.Class.Known() {' "${b}")"
if [ "${nans}" -ne 1 ] || [ "${nwire}" -ne 1 ] || [ "${nimport}" -ne 1 ] || [ "${nknown}" -ne 1 ]; then
    echo "gpcc-f-record-the-model-class: expected one closeClass site in ${a}, one wire-claim construction" >&2
    echo "                              and one envelope import in ${v}, and one class-recognition clause" >&2
    echo "                              in ${b}; found ${nans}, ${nwire}, ${nimport} and ${nknown}. The" >&2
    echo "                              closure or the wire mapper has been reshaped — re-author this" >&2
    echo "                              mutant." >&2
    exit 1
fi

perl -pi -e 's/\tclass := closeClass\(c\.Class\)/\tclass := c.Class/' "${a}"
perl -0pi -e 's/\t\tout\[i\] = wireClaim\{Text: c\.Text, Citations: cites, Class: string\(c\.Class\)\}\n/\t\tcls := c.Class\n\t\tif !cls.Known() {\n\t\t\tcls = envelope.Ungrounded\n\t\t}\n\t\tout[i] = wireClaim{Text: c.Text, Citations: cites, Class: string(cls)}\n/' "${v}"

if grep -q 'closeClass(c.Class)' "${a}"; then
    echo "gpcc-f-record-the-model-class: the answer assembler still closes the class set — mutation did not" >&2
    echo "                              apply, so nothing non-canonical would reach the record." >&2
    exit 1
fi
if ! grep -q 'cls = envelope.Ungrounded' "${v}"; then
    echo "gpcc-f-record-the-model-class: the wire mapper does not close the set — mutation did not apply," >&2
    echo "                              and a RED would be gpcc-a's (the wire carrying it) rather than this" >&2
    echo "                              arm's (the RECORD carrying it while the wire is clean)." >&2
    exit 1
fi
if ! grep -q 'Class: string(cls)' "${v}"; then
    echo "gpcc-f-record-the-model-class: the wire claim is not built from the closed class — mutation did" >&2
    echo "                              not apply." >&2
    exit 1
fi
if ! grep -q 'if !c.Class.Known() {' "${b}"; then
    echo "gpcc-f-record-the-model-class: the citation-survival clause was removed too. This mutant must" >&2
    echo "                              leave it standing, or the RED cannot attribute to the recorded" >&2
    echo "                              CLASS." >&2
    exit 1
fi
exit 0
