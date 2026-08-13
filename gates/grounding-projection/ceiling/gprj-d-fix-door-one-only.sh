#!/usr/bin/env sh
# MUTANT (G-PRJ-d) — the frame rule is MOVED off the shared verdict and installed at DOOR 1 only, so the
# model's own citation is checked for the frame and the PRODUCT'S OWN UPGRADE is not. CONTRACT §6 item 4,
# and this is `24GROUND-P12`'s exact shape one finding later.
#
# THE STORY. `24GROUND-P12` was measured HIGH because a correct veto sat off the majority path: `attribute()`
# runs only over claims the answer turn left UNCITED, so a claim the model cited itself was never put to it.
# The repair widened the ASSEMBLY. The symmetric mistake is this one — put the new rule where the last
# finding was found, at `services/agent`'s citation-survival rule, and the door the last finding was NOT
# about is left open. Door 2 is the one where the product itself attaches the footnote, which `docs/00`:115
# calls out by name: the accepted shape is *the model asserts, the product vetoes*, and on this door the
# product asserts. `PRJ-2` exists for exactly this and the CONTRACT froze it before any fix existed.
#
# IT IS NOT A DISABLE, IT IS A MOVE — flagged in advance by the builder (REPORT §HOLES 5), because the fix
# landed at the ONE home both doors call and so there is no line whose deletion reaches one door and not the
# other. The mutation therefore (a) deletes the frame parity loop from `api/grounding`, (b) carries the
# lexicon and its reader across to `services/agent` — EXTRACTED FROM THE PRODUCT'S OWN SOURCE, never
# retyped, so this mutant cannot drift from the rule it is moving — and (c) applies the parity inside
# `backing.backs`, which only `keptCitations` calls.
#
# WHAT SURVIVES, AND IT IS ASSERTED. `cmd/scd/attribute.go`'s call to `grounding.ChunkBacksClaim` is left
# EXACTLY as it is: door 2 still asks the veto, the veto still answers with conditions (1)-(3), and the
# answer is still `true` for a frame-strip. So a RED here says "the upgrade path attached a footnote to a
# projection", never "the veto stopped running" — `G-PRJ-a` staying GREEN under this mutant is the other
# half of that attribution and is what makes `d` a distinct arm rather than a second copy of `a`.
#
# Verified against CODE, never comments: the anchors are the parity loop in the shared home and the single
# `return grounding.ChunkBacksClaim(text, claim)` in `backing.backs`; the post-conditions assert the loop is
# gone from the shared home, the moved rule compiles into `services/agent` with the product's own lexicon
# text, and door 2's call site is untouched.
set -eu
s=api/grounding/support.go
b=services/agent/backing.go
a=cmd/scd/attribute.go
m=services/agent/frame_gprj_mutant.go

nframe="$(grep -c 'claimFrames := frameOperatorsIn(claim)' "${s}")"
nlex="$(grep -c '^var frameOperators = map\[string\]bool{' "${s}")"
nrdr="$(grep -c '^func frameOperatorsIn(s string) map\[string\]bool {' "${s}")"
nbacks="$(grep -c '	return grounding.ChunkBacksClaim(text, claim)' "${b}")"
ndoor2="$(grep -c 'if !grounding.ChunkBacksClaim(byID\[id\], c.Text) {' "${a}")"
if [ "${nframe}" -ne 1 ] || [ "${nlex}" -ne 1 ] || [ "${nrdr}" -ne 1 ] || [ "${nbacks}" -ne 1 ] || [ "${ndoor2}" -ne 1 ]; then
    echo "gprj-d-fix-door-one-only: expected one frame-parity loop, one lexicon and one lexicon reader in" >&2
    echo "                         ${s}, one veto call in backing.backs and one in ${a}; found ${nframe}," >&2
    echo "                         ${nlex}, ${nrdr}, ${nbacks}, ${ndoor2}. The veto or its doors have been" >&2
    echo "                         reshaped — re-author this mutant." >&2
    exit 1
fi
if [ -e "${m}" ]; then
    echo "gprj-d-fix-door-one-only: ${m} already exists; refusing to overwrite a real file." >&2
    exit 1
fi

# (b) carry the rule across — EXTRACTED from the product source, so the moved rule is byte-identical to
# the one being moved and this mutant cannot silently weaken it.
{
    printf 'package agent\n\n'
    printf '// MUTANT (gprj-d-fix-door-one-only): the frame rule, moved off the shared verdict to DOOR 1.\n'
    printf '// Extracted verbatim from api/grounding/support.go by the mutant script.\n\n'
    printf 'import "strings"\n\n'
    sed -n '/^func frameOperatorsIn(s string) map\[string\]bool {/,/^}/p' "${s}"
    printf '\n'
    sed -n '/^var frameOperators = map\[string\]bool{/,/^}/p' "${s}"
} > "${m}"

# (a) delete the parity loop from the shared home both doors call.
perl -0pi -e 's/\tclaimFrames := frameOperatorsIn\(claim\)\n\tfor op := range frameOperatorsIn\(chunkText\) \{\n\t\tif !claimFrames\[op\] \{\n\t\t\treturn false\n\t\t\}\n\t\}\n\n//' "${s}"

# (c) re-apply it at door 1 only.
perl -0pi -e 's/\treturn grounding\.ChunkBacksClaim\(text, claim\)\n/\tif !grounding.ChunkBacksClaim(text, claim) {\n\t\treturn false\n\t}\n\tclaimFrames := frameOperatorsIn(claim)\n\tfor op := range frameOperatorsIn(text) {\n\t\tif !claimFrames[op] {\n\t\t\treturn false\n\t\t}\n\t}\n\treturn true\n/' "${b}"

git add -- "${m}"

if grep -q 'claimFrames := frameOperatorsIn(claim)' "${s}"; then
    echo "gprj-d-fix-door-one-only: the frame condition is still in the SHARED home — mutation did not" >&2
    echo "                         apply, so both doors still carry it and this mutant measures nothing." >&2
    exit 1
fi
if ! grep -q 'for op := range frameOperatorsIn(text) {' "${b}"; then
    echo "gprj-d-fix-door-one-only: the frame rule did not land at door 1 — mutation did not apply, and a" >&2
    echo "                         RED would be gprj-a's (the rule deleted outright) rather than this" >&2
    echo "                         arm's (the rule present at ONE door)." >&2
    exit 1
fi
if ! grep -q '^var frameOperators = map\[string\]bool{' "${m}"; then
    echo "gprj-d-fix-door-one-only: the lexicon was not extracted into ${m} — the moved rule would be" >&2
    echo "                         weaker than the one it replaced." >&2
    exit 1
fi
if ! grep -q '"once": true' "${m}"; then
    echo "gprj-d-fix-door-one-only: the extracted lexicon does not carry the fixture's own frame operator," >&2
    echo "                         so door 1 would refuse nothing and G-PRJ-a would red for the wrong" >&2
    echo "                         reason." >&2
    exit 1
fi
if ! grep -q 'if !grounding.ChunkBacksClaim(byID\[id\], c.Text) {' "${a}"; then
    echo "gprj-d-fix-door-one-only: door 2's veto call was disturbed. It must be left EXACTLY as it is, or" >&2
    echo "                         a RED cannot attribute to the door rather than to the veto." >&2
    exit 1
fi
exit 0
