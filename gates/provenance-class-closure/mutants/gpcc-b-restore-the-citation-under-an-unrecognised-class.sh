#!/usr/bin/env sh
# MUTANT (G-PCC-b) — the whole closure gap, restored: the model's own class token reaches the wire AND keeps
# its corpus footnote. This is `24GROUND-P13` end to end, and it is the state prover pass 152 MEASURED on the
# box (`WIRE [{"class":"Measured","citations":["prover-chunk-1"]}]`).
#
# CONTRACT §6 item 2 asked for a mutant that reds `G-PCC-b` while the class canonicalisation stays in place.
# THAT MUTANT DOES NOT EXIST, and the reason is structural rather than incidental — the builder measured it
# first (`REPORT-24GROUND-P13-builder.md` §4) and this reviewer re-measured it as `gpcc-d`. If the class is
# still canonicalised, the served class is `ungrounded`, and `G-PCC-b` EXEMPTS canonical non-`measured`
# classes from the backing check by recorded design (CONTRACT §3's ceiling). So `b` cannot see it, and it is
# `d` — the report half — that reds. `CONTRACT.md` change-log row 2 records the correction; this mutant is
# what item 2 was actually for.
#
# WHAT IT PROVES THAT `gpcc-a` DOES NOT. `G-PCC-b`'s first clause is `PCC-2` — the census selects on *carries
# a citation*, never on *class == measured*. Under this mutant the witness is served with a resolving corpus
# citation under the token `Measured`, and EVERY OTHER CENSUS IN THIS FAMILY SKIPS IT: `G-VCV-a`'s selector is
# `class != "measured" || len(citations) == 0 -> continue`, which is the defect's own predicate. Run
# `gates/grounding-veto-coverage` under this mutation and it stays GREEN. That is the whole of
# `24GROUND-P13`'s gate-shape half, and this arm is the only thing in the tree that can see it.
#
# THE VETO AND THE RESOLUTION CHECK ARE DELIBERATELY LEFT STANDING, and both are asserted after the mutation.
# A mutant that removed them would be `gvcv-a` — a much cruder regression — and a RED could no longer
# attribute to the class-recognition gap.
#
# Verified against CODE, never comments: the anchors are the two assignment statements and the `if` CONDITION
# with its punctuation; the post-conditions assert all three deletions landed and that the two surviving
# checks are still there.
set -eu
a=services/agent/answer.go
r=services/agent/report.go
b=services/agent/backing.go

nans="$(grep -c 'class := closeClass(c.Class)' "${a}")"
nrep="$(grep -c 'class := closeClass(l.Class)' "${r}")"
nknown="$(grep -c 'if !c.Class.Known() {' "${b}")"
nveto="$(grep -c 'if c.Class == envelope.Measured && !b.backs(id, c.Text) {' "${b}")"
nresolve="$(grep -c 'grounding.ResolveCitation(cite, known)' "${b}")"
if [ "${nans}" -ne 1 ] || [ "${nrep}" -ne 1 ] || [ "${nknown}" -ne 1 ] \
   || [ "${nveto}" -ne 1 ] || [ "${nresolve}" -ne 1 ]; then
    echo "gpcc-b-restore-the-citation-under-an-unrecognised-class: expected one closeClass site in each" >&2
    echo "        assembler and, in ${b}, one class-recognition clause, one veto condition and one citation" >&2
    echo "        resolution; found ${nans}, ${nrep}, ${nknown}, ${nveto} and ${nresolve}. The closure has" >&2
    echo "        been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\tclass := closeClass\(c\.Class\)/\tclass := c.Class/' "${a}"
perl -pi -e 's/\tclass := closeClass\(l\.Class\)/\tclass := l.Class/' "${r}"
perl -0pi -e 's/\t\tif !c\.Class\.Known\(\) \{\n\t\t\tcontinue\n\t\t\}\n//' "${b}"

if grep -q 'closeClass(c.Class)' "${a}" || grep -q 'closeClass(l.Class)' "${r}"; then
    echo "gpcc-b-restore-the-citation-under-an-unrecognised-class: an assembler still closes the class set" >&2
    echo "        — mutation did not apply." >&2
    exit 1
fi
if grep -q 'if !c.Class.Known() {' "${b}"; then
    echo "gpcc-b-restore-the-citation-under-an-unrecognised-class: the citation-survival clause survived —" >&2
    echo "        mutation did not apply, and the witness would still lose its footnote." >&2
    exit 1
fi
if ! grep -q 'if c.Class == envelope.Measured && !b.backs(id, c.Text) {' "${b}"; then
    echo "gpcc-b-restore-the-citation-under-an-unrecognised-class: the support veto was removed too. This" >&2
    echo "        mutant must leave it standing, or the RED is gvcv-a's and not this arm's." >&2
    exit 1
fi
if ! grep -q 'grounding.ResolveCitation(cite, known)' "${b}"; then
    echo "gpcc-b-restore-the-citation-under-an-unrecognised-class: the citation RESOLUTION check was removed" >&2
    echo "        too. This mutant must leave it standing, or the served citation would be a dangling one" >&2
    echo "        and the RED would certify the wrong rule." >&2
    exit 1
fi
exit 0
