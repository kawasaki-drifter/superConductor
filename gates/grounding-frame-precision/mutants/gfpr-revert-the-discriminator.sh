#!/usr/bin/env sh
# MUTANT (G-FPR-hom / G-FPR-adj) — CONTRACT §6 item 1. The fix added a sense discriminator
# (frameOperatorSenseActive) in frameOperatorsIn, a "for"+gerund purpose carve-out in dropsScopeAdjunct,
# and two pronoun/placeholder entries ("they", "something") in structuralStopwords so a claim that
# generalises a dropped noun is not refused on the lexical coverage path. This mutant reverts all three
# to the bare lexicon/bound membership test the finding was filed against.
#
# Verified against CODE, never comments: the anchors are the three sites the fix added/changed.
#
# PREDICTED EFFECT: G-FPR-hom/G-FPR-adj go RED (the four admit-rows are wrongly refused again, exactly as
# CONTRACT §3 measured at HEAD before the fix) while G-FPR-ctl stays green (none of its three rows
# exercise any of the three reverted mechanisms — MEASURED directly by this reviewer, isolating the
# structuralStopwords half alone, before writing this mutant: reverting it alone already reds
# GFPRlex's hom_states/hom_target rows while GFPRreal and G-FPR-ctl stay unaffected).
set -eu
s=api/grounding/support.go

# --- half 1: frameOperatorsIn stops consulting the sense discriminator ---------------------------------
anchor1='			if !frameOperators[op] {
				continue
			}
			if !frameOperatorSenseActive(op, toks, i, n) {
				continue
			}
			out[op] = true'

n1="$(grep -c 'if !frameOperatorSenseActive(op, toks, i, n) {' "${s}")"
if [ "${n1}" -ne 1 ]; then
    echo "gfpr-revert-the-discriminator: expected exactly one frameOperatorSenseActive call site in" >&2
    echo "        ${s}; found ${n1}. The guard has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement1='			if !frameOperators[op] {
				continue
			}
			// MUTANT gfpr-revert-the-discriminator: sense check removed — bare surface-string match.
			out[op] = true'

# --- half 2: dropsScopeAdjunct stops exempting the "for"+gerund purpose reading --------------------------
anchor2='		if clean[i] == "for" && i+n < len(clean) && strings.HasSuffix(clean[i+n], "ing") {
			continue
		}'

n2="$(grep -c 'if clean\[i\] == "for" && i+n < len(clean) && strings.HasSuffix(clean\[i+n\], "ing") {' "${s}")"
if [ "${n2}" -ne 1 ]; then
    echo "gfpr-revert-the-discriminator: expected exactly one purpose-gerund carve-out in ${s};" >&2
    echo "        found ${n2}. The guard has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement2='		// MUTANT gfpr-revert-the-discriminator: purpose-gerund carve-out removed.'

# --- half 3: structuralStopwords stops excluding "they"/"something" from content tokens -----------------
anchor3='	"do": true, "did": true, "under": true, "they": true, "something": true,'

n3="$(grep -c '"do": true, "did": true, "under": true, "they": true, "something": true,' "${s}")"
if [ "${n3}" -ne 1 ]; then
    echo "gfpr-revert-the-discriminator: expected exactly one they/something stopword row in ${s};" >&2
    echo "        found ${n3}. The guard has been reshaped — re-author this mutant." >&2
    exit 1
fi

replacement3='	"do": true, "did": true, "under": true,'

python3 - "${s}" "${anchor1}" "${replacement1}" "${anchor2}" "${replacement2}" "${anchor3}" "${replacement3}" <<'PYEOF'
import sys
path, a1, r1, a2, r2, a3, r3 = sys.argv[1:8]
with open(path) as f:
    text = f.read()
for anchor in (a1, a2, a3):
    if text.count(anchor) != 1:
        sys.stderr.write("gfpr-revert-the-discriminator: anchor not found exactly once in " + path + ":\n" + anchor + "\n")
        sys.exit(1)
text = text.replace(a1, r1, 1)
text = text.replace(a2, r2, 1)
text = text.replace(a3, r3, 1)
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gfpr-revert-the-discriminator: sense check removed' "${s}"; then
    echo "gfpr-revert-the-discriminator: half 1 did not apply." >&2
    exit 1
fi
if ! grep -q 'MUTANT gfpr-revert-the-discriminator: purpose-gerund carve-out removed' "${s}"; then
    echo "gfpr-revert-the-discriminator: half 2 did not apply." >&2
    exit 1
fi
if grep -q '"do": true, "did": true, "under": true, "they": true, "something": true,' "${s}"; then
    echo "gfpr-revert-the-discriminator: half 3 did not apply." >&2
    exit 1
fi
if grep -q 'if !frameOperatorSenseActive(op, toks, i, n) {' "${s}"; then
    echo "gfpr-revert-the-discriminator: the original sense-check call survived." >&2
    exit 1
fi
if ! grep -q '^func frameOperatorSenseActive(' "${s}"; then
    echo "gfpr-revert-the-discriminator: frameOperatorSenseActive must SURVIVE (unused is a compile" >&2
    echo "        error in Go only for local vars, not funcs — but it must still exist so the RED is" >&2
    echo "        the veto's behaviour, not a build failure)." >&2
    exit 1
fi
