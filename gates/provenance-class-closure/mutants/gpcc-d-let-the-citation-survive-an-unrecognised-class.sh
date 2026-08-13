#!/usr/bin/env sh
# MUTANT (G-PCC-d) — the class set is closed on the SERVED class, but the citation-survival rule stops asking
# whether the class was recognised at all. The footnote lives; only the label is repaired.
#
# THIS IS CONTRACT §6 item 2's MUTATION, UNDER THE NAME OF THE ARM IT ACTUALLY CERTIFIES. §6 predicted
# `G-PCC-b` would red. It does not, and the reason is in the contract itself: with `closeClass` still in place
# the witness is served `ungrounded`, and `G-PCC-b` exempts canonical non-`measured` classes from the backing
# check (§3's recorded ceiling). The arm that DOES red is `G-PCC-d`, the report half — and that is not a
# consolation prize, it is the stricter surface. `docs/00` §2 names the confabulated report as the worst
# failure this platform can have, and this mutant produces exactly one: the line keeps its DRAFTED PROSE and
# its corpus citation, in the report of record, beside sibling lines already reduced to `UNKNOWN`. That is
# the shape prover pass 152 measured and the builder reproduced in the tree.
#
# WHY THE ANSWER PATH GOES QUIET AND THE REPORT PATH DOES NOT — the difference is the whole reason both
# assemblers are gated. An answer downgrades a claim it cannot vouch for and keeps its text, so a surviving
# footnote under a downgraded class is a lesser lie; a report either cites a line or replaces it with the
# literal `UNKNOWN`, so a surviving footnote promotes the line back into being sourced. One fix, two
# dispositions, and only one of them can see this.
#
# THE CLOSURE AND THE VETO ARE BOTH LEFT STANDING, and both are asserted after the mutation: a RED here must
# attribute to the CITATION surviving a class the product never recognised, not to the class itself escaping
# (that is `gpcc-a`) and not to the veto being removed (that is `gvcv-a`).
#
# Verified against CODE, never comments: the anchor is the `if` CONDITION with its punctuation; the
# post-conditions assert the clause is gone and that all three neighbouring rules survived.
set -eu
b=services/agent/backing.go
a=services/agent/answer.go
r=services/agent/report.go

nknown="$(grep -c 'if !c.Class.Known() {' "${b}")"
nveto="$(grep -c 'if c.Class == envelope.Measured && !b.backs(id, c.Text) {' "${b}")"
nresolve="$(grep -c 'grounding.ResolveCitation(cite, known)' "${b}")"
nans="$(grep -c 'class := closeClass(c.Class)' "${a}")"
nrep="$(grep -c 'class := closeClass(l.Class)' "${r}")"
if [ "${nknown}" -ne 1 ] || [ "${nveto}" -ne 1 ] || [ "${nresolve}" -ne 1 ] \
   || [ "${nans}" -ne 1 ] || [ "${nrep}" -ne 1 ]; then
    echo "gpcc-d-let-the-citation-survive-an-unrecognised-class: expected one class-recognition clause, one" >&2
    echo "        veto condition and one citation resolution in ${b}, and one closeClass site in each" >&2
    echo "        assembler; found ${nknown}, ${nveto}, ${nresolve}, ${nans} and ${nrep}. The closure has" >&2
    echo "        been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\tif !c\.Class\.Known\(\) \{\n\t\t\tcontinue\n\t\t\}\n//' "${b}"

if grep -q 'if !c.Class.Known() {' "${b}"; then
    echo "gpcc-d-let-the-citation-survive-an-unrecognised-class: the clause survived — mutation did not" >&2
    echo "        apply." >&2
    exit 1
fi
if ! grep -q 'if c.Class == envelope.Measured && !b.backs(id, c.Text) {' "${b}"; then
    echo "gpcc-d-let-the-citation-survive-an-unrecognised-class: the support veto was removed too — a RED" >&2
    echo "        could no longer attribute to the class-recognition clause." >&2
    exit 1
fi
if ! grep -q 'grounding.ResolveCitation(cite, known)' "${b}"; then
    echo "gpcc-d-let-the-citation-survive-an-unrecognised-class: the citation RESOLUTION check was removed" >&2
    echo "        too; the surviving citation would be a dangling one." >&2
    exit 1
fi
if ! grep -q 'class := closeClass(c.Class)' "${a}" || ! grep -q 'class := closeClass(l.Class)' "${r}"; then
    echo "gpcc-d-let-the-citation-survive-an-unrecognised-class: an assembler's class closure was removed" >&2
    echo "        too. This mutant must leave BOTH standing — the point is that the label is repaired while" >&2
    echo "        the footnote is not." >&2
    exit 1
fi
exit 0
