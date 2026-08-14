#!/usr/bin/env sh
# MUTANT (G-FPS-b) — the site-independent condition is taken back out of the veto, so the frame is decided
# ONLY by the material before the first comma again. This is `24GROUND-P16` itself, restored, and it is this
# unit's spine: the shipped corpus row (`coolant-spec.txt` line 3) goes back to being served as backed.
#
# CONTRACT §7's HYPOTHESIS WAS WRONG AND THIS IS THE CORRECTION (recorded in the change log and in
# REVIEW-r128 §3). §7 item 1 predicted `gfps-a-narrow-the-rule-to-the-leading-site` — "decide only on the
# material before the first comma" — as an edit to the FRONTED-adjunct rule. That mutation reds nothing: the
# fronted rule is ALREADY leading-only, and every fronted row of §4 is now double-covered by it and by the
# site-independent condition, so narrowing either half leaves the other holding. **The builder said this
# first**, in `REPORT-24GROUND-P16-builder.md` §5b, and measured it: only the TRAILING rows are carried by
# one condition alone. The one coherent revert is therefore removing the site-independent condition, which is
# what "`24GROUND-P16` restored" means, and it is one edit rather than two unrelated ones.
#
# THE STORY. A round from now, a reader sees two frame conditions doing what looks like the same job on every
# row the unit's own fronted tables carry, and deletes the newer one as redundant. It demonstrably IS
# redundant — for every fronted row in this repo. The rows it is not redundant for are the trailing ones, and
# those are the finding.
#
# THE FUNCTION SURVIVES, UNUSED, so the RED is the veto's BEHAVIOUR and not a compile error. A mutant whose
# red is a build failure certifies nothing about a gate (docs/04 #3).
#
# WHAT SURVIVES, ASSERTED AFTER THE MUTATION: the fronted-adjunct condition (5), the frame-operator parity
# loop (4), and the head table itself. PREDICTED (a hypothesis, measured at acceptance): `G-FPS-b` RED,
# `G-FPS-a` RED with it, `-c` `-d` `-e` `-r` GREEN.
#
# Verified against CODE, never comments: the anchor is the condition-(6) guard statement.
set -eu
s=api/grounding/support.go

nguard="$(grep -c -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}")"
nfronted="$(grep -c -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}")"
nparity="$(grep -c -F '	for op := range frameOperatorsIn(chunkText) {' "${s}")"
nfunc="$(grep -c -F 'func dropsScopeAdjunct(sentence string, claimToks []string) bool {' "${s}")"
if [ "${nguard}" -ne 1 ] || [ "${nfronted}" -ne 1 ] || [ "${nparity}" -ne 1 ] || [ "${nfunc}" -ne 1 ]; then
    echo "gfps-b-restore-the-leading-site-only-rule: expected exactly one condition-(6) guard, one" >&2
    echo "        condition-(5) guard, one frame-parity loop and one dropsScopeAdjunct definition in" >&2
    echo "        ${s}; found ${nguard}, ${nfronted}, ${nparity}, ${nfunc}. The veto has been" >&2
    echo "        reshaped — re-author this mutant." >&2
    exit 1
fi

# The guard, out of the veto. The function itself stays (unused), so the RED is behavioural.
perl -0pi -e 's/\tif dropsScopeAdjunct\(chunkText, claimToks\) \{\n\t\treturn false\n\t\}\n\n//' "${s}"

if grep -q -F '	if dropsScopeAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfps-b-restore-the-leading-site-only-rule: the condition-(6) guard survived — mutation did" >&2
    echo "        not apply." >&2
    exit 1
fi
if ! grep -q -F 'func dropsScopeAdjunct(sentence string, claimToks []string) bool {' "${s}"; then
    echo "gfps-b-restore-the-leading-site-only-rule: dropsScopeAdjunct was deleted as well. It must" >&2
    echo "        SURVIVE unused, so the RED is the veto's behaviour and not a compile error." >&2
    exit 1
fi
if ! grep -q -F '	if dropsFrontedAdjunct(chunkText, claimToks) {' "${s}"; then
    echo "gfps-b-restore-the-leading-site-only-rule: the condition-(5) guard was removed as well. It" >&2
    echo "        must survive, or the RED attributes to 'the frame rule is gone' rather than to the" >&2
    echo "        SITE-independent half of it." >&2
    exit 1
fi
if ! grep -q -F '	for op := range frameOperatorsIn(chunkText) {' "${s}"; then
    echo "gfps-b-restore-the-leading-site-only-rule: the frame-parity loop was removed as well." >&2
    exit 1
fi
