#!/usr/bin/env sh
# MUTANT (G-PRJ-d, per CONTRACT §6 item 5) — the product's own upgrade attaches the id the attribution turn
# named WITHOUT asking whether the chunk backs the claim. The door is not forgotten; it is opened wide.
#
# THE STORY. `attribute()` is the product ASSERTING provenance on the model's behalf — `docs/00`:115's shape
# inverted, and the reason `PRJ-2` names both doors separately. Its one guard is the veto call on
# `cmd/scd/attribute.go:62`. Delete it and the rule becomes: whatever id the attribution turn says, that is
# the footnote. The model in that turn is asked a much easier question over a much looser prompt, and the
# gate fixture's own scripted completer answers it LOOSELY on purpose (REPORT §2b) — so this mutant is the
# state in which the product trusts a second model turn with no veto at all.
#
# PREDICTION, RECORDED BEFORE RUNNING (CONTRACT §6 says each of these is a HYPOTHESIS): §6 predicts
# `G-PRJ-d` goes RED. THIS REVIEWER EXPECTS IT TO STAY GREEN, and is writing the mutant to find out rather
# than to be right. The reason: `24GROUND-P12`'s landed fix put the same veto DOWNSTREAM, in
# `keptCitations`, over every `measured` claim carrying a citation whoever supplied it — so a footnote this
# mutant attaches is dropped again at the assembly and the claim is downgraded before it reaches any served
# surface. If that is what happens, the honest reading is not "the mutant is bad" but "`G-PRJ-d` is
# certified by the SHARED condition, not by `attribute()`'s own veto", and it belongs in the record as a
# measured ceiling of this unit rather than as a certification. See REVIEW §3.
#
# Verified against CODE, never comments: the anchor is the veto call and its `continue` in the upgrade loop;
# the post-conditions assert the guard is gone and that the citation is still assigned from the model's own
# named id (never invented) so the mutant remains a shippable defect and not nonsense.
set -eu
a=cmd/scd/attribute.go

nveto="$(grep -c 'if !grounding.ChunkBacksClaim(byID\[id\], c.Text) {' "${a}")"
ncite="$(grep -c '		c.Citations = \[\]string{id}' "${a}")"
if [ "${nveto}" -ne 1 ] || [ "${ncite}" -ne 1 ]; then
    echo "gprj-e-attach-the-citation-unconditionally: expected exactly one veto call and one citation" >&2
    echo "                                           assignment in ${a}; found ${nveto} and ${ncite}." >&2
    echo "                                           The upgrade path has been reshaped — re-author this" >&2
    echo "                                           mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\tif !grounding\.ChunkBacksClaim\(byID\[id\], c\.Text\) \{\n\t\t\tcontinue \/\/ VETO: the asserted chunk does not back the claim \(24GROUND-P4, the ONE home\)\n\t\t\}\n//' "${a}"

if grep -q 'if !grounding.ChunkBacksClaim(byID\[id\], c.Text) {' "${a}"; then
    echo "gprj-e-attach-the-citation-unconditionally: the upgrade still vetoes — mutation did not apply." >&2
    exit 1
fi
if ! grep -q '		c.Citations = \[\]string{id}' "${a}"; then
    echo "gprj-e-attach-the-citation-unconditionally: the citation assignment was removed too, so the door" >&2
    echo "                                           attaches nothing and the mutant measures nothing." >&2
    exit 1
fi
if ! grep -q 'id, ok := e.attributeOne(ctx, model, c.Text, ids, contextText)' "${a}"; then
    echo "gprj-e-attach-the-citation-unconditionally: the attribution turn itself was disturbed. The id must" >&2
    echo "                                           still come from the MODEL — a mutant that invents a" >&2
    echo "                                           citation is a different defect." >&2
    exit 1
fi
exit 0
