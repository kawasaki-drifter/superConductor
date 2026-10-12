#!/usr/bin/env sh
# MUTANT (G-PCX-ctl-isolated) — CONTRACT §6 item 2. Widens admitsBlockRelocation's general block-
# relocation condition by dropping SUP-5's own symmetric length floor on `rest` (CONTRACT.md §6 item 2 /
# OPEN-FINDINGS 24GROUND-P39's own named regression shape: "the length bound must be symmetric" — this
# mutant is that regression, reintroduced on purpose). Without it, ANY candidate block that appears
# literally in the chunk is treated as "the chunk's own material, moved once" even when what is LEFT
# BEHIND after excising it is not itself the chunk's own literal remainder — i.e. "any reordering of this
# chunk's tokens is a relocation" rather than "this chunk's tokens, cut once and reinserted, with
# everything else held fixed."
#
# Verified against CODE, never comments: the anchor is the exact `if` line guarding the general
# (non-appositive-specific) relocation check.
#
# PREDICTED EFFECT: G-PCX-ctl-isolated goes RED (wrongly ADMITTED) — its claim relocates "primarily" from
# the vehicle/helicopter clause to the dog-handlers clause, which contains a candidate block
# ("vehicle"/"helicopter"/"crews"/"self-defence"/… or any other) that literally reappears in the chunk,
# even though the claim as a whole is not the chunk's material cut once and reinserted. G-PCX-foot/
# G-PCX-headop stay green (the widening can only ADMIT more, never refuse something it didn't before).
# G-PCX-ctl stays green too — it never reaches admitsBlockRelocation at all (CONTRACT §3/§5 item 7: it is
# refused upstream by adjunctGuard over the dropped "for self-defence" phrase), which is exactly why
# G-PCX-ctl is NOT the signal for this mutant and G-PCX-ctl-isolated is.
set -eu
s=api/grounding/support.go

anchor='			if len(rest) >= 2 && containsRun(chunkToks, block) && containsRun(chunkToks, rest) {
				return true
			}'

n="$(grep -c 'if len(rest) >= 2 && containsRun(chunkToks, block) && containsRun(chunkToks, rest) {' "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gpcx-widen-ctl: expected exactly one general block-relocation condition in ${s};" >&2
    echo "        found ${n}. The function has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement='			// MUTANT gpcx-widen-ctl: symmetric rest>=2 floor and rest-literal-match dropped -- any
			// candidate block found in the chunk now counts as "moved", whatever is left over.
			if containsRun(chunkToks, block) {
				return true
			}'

python3 - "${s}" "${anchor}" "${replacement}" <<'PYEOF'
import sys
path, anchor, replacement = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path) as f:
    text = f.read()
if text.count(anchor) != 1:
    sys.stderr.write("gpcx-widen-ctl: anchor not found exactly once in " + path + "\n")
    sys.exit(1)
text = text.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gpcx-widen-ctl: symmetric rest>=2 floor' "${s}"; then
    echo "gpcx-widen-ctl: mutation did not apply." >&2
    exit 1
fi
if grep -q 'if len(rest) >= 2 && containsRun(chunkToks, block) && containsRun(chunkToks, rest) {' "${s}"; then
    echo "gpcx-widen-ctl: the original symmetric-floor condition survived." >&2
    exit 1
fi
