#!/usr/bin/env sh
# MUTANT (G-PCC-e) — the report path refuses the world: every line becomes the literal `UNKNOWN`, whatever
# survived. The report floor's own degenerate, and it is NOT one of CONTRACT §6's four.
#
# WHY IT WAS ADDED AT ACCEPTANCE, RECORDED AS A REVIEWER CORRECTION. §6 item 3 predicted that
# `gpcc-c-canonicalise-everything-to-ungrounded` would red BOTH `G-PCC-c` and `G-PCC-e`. Measured, it reds
# only `c`: the report keeps the text of any line whose citation survives whatever class it is served under,
# so a collapse of the SERVED class is invisible to the report floor. Left there, `G-PCC-e` would be a green
# nobody had ever made red — the "control arm that cannot fail" `REVIEW-r107` names, and precisely the state
# `scripts/mutants.sh --verify-coverage` exists to refuse. So the report path gets its own over-refusal
# mutant, aimed at the rule `G-PCC-e` actually guards.
#
# THE STORY, AND IT IS A ONE-CHARACTER SHIP. `docs/07` §3 makes an ungroundable line the literal `UNKNOWN`,
# and `G-PCC-d` demands at least one. A comparison that widens from `== 0` to `>= 0` — an operator slip, or a
# deliberate "be safe, we cannot vouch for any of it" — satisfies `d` completely and turns the report of
# record into a page of `UNKNOWN` with every fact the corpus genuinely holds deleted from it. `docs/01` §7's
# over-refusal wall, on the surface `docs/00` §5's no-terminal operator is left with. The REFUSE half and the
# ADMIT half of the report are two different rules and this is the mutant that proves the second one is load-
# bearing.
#
# THE CITATION MACHINERY IS DELIBERATELY LEFT INTACT — `keptCitations` is still called and its result is still
# computed — so a RED attributes to the DISPOSITION and not to citations having stopped working.
#
# Verified against CODE, never comments: the anchor is the branch CONDITION with its punctuation, and the
# post-conditions assert the widened condition landed and that the citation call survived.
set -eu
f=services/agent/report.go

nbranch="$(grep -c 'if len(kept) == 0 {' "${f}")"
nkept="$(grep -c 'kept := keptCitations(l, known, back)' "${f}")"
nunknown="$(grep -c 'grounding.Claim{Text: Unknown, Citations: nil, Class: envelope.Ungrounded}' "${f}")"
if [ "${nbranch}" -ne 1 ] || [ "${nkept}" -ne 1 ] || [ "${nunknown}" -ne 1 ]; then
    echo "gpcc-e-report-every-line-is-UNKNOWN: expected exactly one ungroundable branch, one keptCitations" >&2
    echo "                                    call and one UNKNOWN construction in ${f}; found ${nbranch}," >&2
    echo "                                    ${nkept} and ${nunknown}. AssembleReport has been reshaped —" >&2
    echo "                                    re-author this mutant." >&2
    exit 1
fi

perl -pi -e 's/\tif len\(kept\) == 0 \{/\tif len(kept) >= 0 {/' "${f}"

if grep -q 'if len(kept) == 0 {' "${f}"; then
    echo "gpcc-e-report-every-line-is-UNKNOWN: the branch condition survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'if len(kept) >= 0 {' "${f}"; then
    echo "gpcc-e-report-every-line-is-UNKNOWN: the widened condition is not in place — mutation did not" >&2
    echo "                                    apply." >&2
    exit 1
fi
if ! grep -q 'kept := keptCitations(l, known, back)' "${f}"; then
    echo "gpcc-e-report-every-line-is-UNKNOWN: the citation-survival call was removed too. This mutant must" >&2
    echo "                                    change only the DISPOSITION, or a RED cannot attribute to it." >&2
    exit 1
fi
exit 0
