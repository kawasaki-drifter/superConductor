#!/usr/bin/env sh
# MUTANT (G-CWP) -- CONTRACT.md §5 item 4. Narrows sharesTopicalContent to the naive mechanism CWP-3
# names as insufficient: "require a shared capitalized/proper-noun entity" (entityGuard's own
# extractEntityWords, reused verbatim on the refusal side) in place of the shipped shared-content-token
# check.
#
# Verified against CODE, never comments: the anchor is sharesTopicalContent's own signature plus a
# brace-balance scan to its matching closing brace.
#
# PREDICTED EFFECT: G-CWP-neg goes RED -- "The seal holds."/"The seal does not hold under peak load." and
# "Valve B is open."/"Valve B is closed." share zero capitalized/acronym entities (extractEntityWords
# returns empty on both rows' claims -- "seal"/"valve B" are ordinary lowercase common nouns, not
# entities), so the narrowed precondition wrongly refuses to poison and both rows flip to ADMITTED. G-CWP-
# ctl-genericword stays green -- the ACOG sentence's entities (Advanced, Combat, Optical, Gunsight, ACOG,
# L129A1, Sharpshooter) share nothing with the SUSAT claim's entities (SUSAT, SA80), so the narrowed
# precondition still correctly declines to poison it, same outcome as the shipped fix, proving this
# mutant is NOT just entityGuard reused on the refusal side.
set -eu
s=api/grounding/support.go

sig='func sharesTopicalContent(sentence, claim string) bool {'
n="$(grep -c "${sig}" "${s}")"
if [ "${n}" -ne 1 ]; then
    echo "gcwp-entity-only-precondition: expected exactly one sharesTopicalContent signature in ${s};" >&2
    echo "        found ${n}. The function has been reshaped -- re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" "${sig}" <<'PYEOF'
import sys
path, sig = sys.argv[1], sys.argv[2]
with open(path) as f:
    text = f.read()
start = text.index(sig)
i = text.index("{", start)
depth = 0
j = i
while True:
    c = text[j]
    if c == "{":
        depth += 1
    elif c == "}":
        depth -= 1
        if depth == 0:
            break
    j += 1
end = j + 1

replacement = (
    "func sharesTopicalContent(sentence, claim string) bool {\n"
    "\t// MUTANT gcwp-entity-only-precondition: narrowed to bare capitalized/proper-noun entity overlap\n"
    "\t// (extractEntityWords, entityGuard's own mechanism, reused here on the refusal side) -- the\n"
    "\t// naive mechanism CWP-3 names as insufficient.\n"
    "\tclaimEntities := make(map[string]bool)\n"
    "\tfor _, w := range extractEntityWords(claim) {\n"
    "\t\tclaimEntities[w] = true\n"
    "\t}\n"
    "\tfor _, w := range extractEntityWords(sentence) {\n"
    "\t\tif claimEntities[w] {\n"
    "\t\t\treturn true\n"
    "\t\t}\n"
    "\t}\n"
    "\treturn false\n"
    "}"
)
text = text[:start] + replacement + text[end:]
with open(path, "w") as f:
    f.write(text)
PYEOF

if ! grep -q 'MUTANT gcwp-entity-only-precondition' "${s}"; then
    echo "gcwp-entity-only-precondition: mutation did not apply." >&2
    exit 1
fi
if grep -q 'claimTopical := topicalTokenSet(claim)' "${s}"; then
    echo "gcwp-entity-only-precondition: the original content-token overlap body survived." >&2
    exit 1
fi
