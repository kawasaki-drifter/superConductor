#!/usr/bin/env sh
# MUTANT (G-PCX-foot) — CONTRACT §6 item 1. Reverts admitsBlockRelocation's appositive-reversal
# carve-out: a length-2 block that is the chunk's own two tokens with their internal order reversed (the
# appositive shape "NOUN, the LABEL," restated as "The LABEL NOUN") is deliberately NOT recognised as a
# relocation of the chunk's own material once this line is gone, exactly the gap G-PCX-foot was filed
# against.
#
# Verified against CODE, never comments: the anchor is the exact `if` block the builder added
# (REPORT-24GROUND-P45-builder-post-r262.md item 3).
#
# PREDICTED EFFECT: G-PCX-foot goes RED (refused again, as CONTRACT §3 measured at HEAD before the fix).
# G-PCX-headop stays green: it never reaches admitsBlockRelocation at all (dropsScopeAdjunct's copula
# carve-out is untouched). G-PCX-ctl/G-PCX-ctl-isolated stay green (refused): removing a carve-out can
# only narrow what the function admits, never widen it, so a correct refusal cannot turn into a wrong
# admission from this deletion alone.
set -eu
s=api/grounding/support.go

anchor='			if len(rest) >= 2 && len(block) == 2 && containsRun(chunkToks, []string{block[1], block[0]}) && containsRun(chunkToks, rest) {
				return true
			}'

n="$(grep -c 'if len(rest) >= 2 && len(block) == 2 && containsRun(chunkToks, \[\]string{block\[1\], block\[0\]}) && containsRun(chunkToks, rest) {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gpcx-revert-foot: expected exactly one appositive-reversal condition in ${s};" >&2
    echo "        found ${n}. The fix has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='			// MUTANT gpcx-revert-foot: appositive-reversal carve-out removed.'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gpcx-revert-foot: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gpcx-revert-foot: appositive-reversal carve-out removed' "${s}"; then
    echo "gpcx-revert-foot: mutation did not apply." >&2
    exit 1
fi
if grep -q 'containsRun(chunkToks, \[\]string{block\[1\], block\[0\]})' "${s}"; then
    echo "gpcx-revert-foot: the original reversed-pair check survived." >&2
    exit 1
fi
