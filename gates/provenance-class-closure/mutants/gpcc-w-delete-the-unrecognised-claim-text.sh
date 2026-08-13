#!/usr/bin/env sh
# MUTANT (G-PCC-w) — the answer path stops DOWNGRADING a claim it cannot vouch for and starts DELETING it:
# the class is closed, the citation is dropped, and the operator never sees the sentence at all. Not one of
# CONTRACT §6's four; added at acceptance so that `G-PCC-w`'s anti-refusal half is certified rather than
# assumed.
#
# THE STORY, AND IT IS A DISPOSITION SOMEONE WOULD ARGUE FOR IN GOOD FAITH. The report path's rule is already
# *delete the prose, emit the literal `UNKNOWN`* (`docs/07` §3), and it is the STRICTER surface — so applying
# the same rule one file over reads like consistency, not like a regression. Every refuse-half arm in this
# unit goes green under it: no non-canonical class is served (`a`), no citation escapes (`b`), the record is
# clean (`f`). What it destroys is the thing CONTRACT §2 item 1 froze BEFORE the fix existed, precisely so it
# could not be traded away later: the claim is served `ungrounded` **with its text intact**. A provenance
# defect repaired by making the answer smaller is `docs/01` §7's over-refusal wall — and the model's sentence,
# marked as ungrounded reasoning, is information the operator is entitled to; silently removing it is a guess
# by omission, which is the failure `24GROUND-P1`'s downgrade exists to avoid.
#
# `G-PCC-w` IS THE ONLY ARM THAT CAN SEE THIS, and that is why it is the premise arm rather than a formality:
# every census in this unit quantifies over what was served, so a fix that serves LESS satisfies all of them.
# (`G-PCC-f` also reds under this mutant — as INCONCLUSIVE, because the witness never reaches the record for
# its census to adjudicate. That is its non-vacuity guard working, and it is recorded here so the second RED
# is not read as a second finding.)
#
# THE CLASS CLOSURE AND THE CITATION RULE ARE BOTH LEFT STANDING, asserted after the mutation: a RED here
# attributes to the DISPOSITION alone.
#
# Verified against CODE, never comments: the anchor is the emitted-claim construction with its punctuation,
# and the post-conditions assert the deletion is in place and the two neighbouring rules survived.
set -eu
a=services/agent/answer.go
b=services/agent/backing.go

nemit="$(grep -c 'emitted\[i\] = grounding.Claim{Text: c.Text, Citations: kept, Class: class}' "${a}")"
nclose="$(grep -c 'class := closeClass(c.Class)' "${a}")"
nknown="$(grep -c 'if !c.Class.Known() {' "${b}")"
if [ "${nemit}" -ne 1 ] || [ "${nclose}" -ne 1 ] || [ "${nknown}" -ne 1 ]; then
    echo "gpcc-w-delete-the-unrecognised-claim-text: expected exactly one emitted-claim construction and one" >&2
    echo "                                          closeClass site in ${a}, and one class-recognition" >&2
    echo "                                          clause in ${b}; found ${nemit}, ${nclose} and" >&2
    echo "                                          ${nknown}. AssembleAnswer has been reshaped —" >&2
    echo "                                          re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\temitted\[i\] = grounding\.Claim\{Text: c\.Text, Citations: kept, Class: class\}\n/\t\ttext := c.Text\n\t\tif !c.Class.Known() {\n\t\t\ttext = ""\n\t\t}\n\t\temitted[i] = grounding.Claim{Text: text, Citations: kept, Class: class}\n/' "${a}"

if grep -q 'grounding.Claim{Text: c.Text, Citations: kept, Class: class}' "${a}"; then
    echo "gpcc-w-delete-the-unrecognised-claim-text: the claim's text still reaches the operator intact —" >&2
    echo "                                          mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'text = ""' "${a}"; then
    echo "gpcc-w-delete-the-unrecognised-claim-text: the deletion is not in place — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'class := closeClass(c.Class)' "${a}"; then
    echo "gpcc-w-delete-the-unrecognised-claim-text: the class closure was removed too. This mutant must" >&2
    echo "                                          leave it standing, or the RED is gpcc-a's." >&2
    exit 1
fi
if ! grep -q 'if !c.Class.Known() {' "${b}"; then
    echo "gpcc-w-delete-the-unrecognised-claim-text: the citation-survival clause was removed too. This" >&2
    echo "                                          mutant must change only the DISPOSITION." >&2
    exit 1
fi
exit 0
