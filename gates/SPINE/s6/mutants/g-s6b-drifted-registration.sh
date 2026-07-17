#!/usr/bin/env sh
# MUTANT (G-S6b) — HAND-BUMPED registered prompt: a Version set independently of Text.
#
# docs/04 #15 and CONTRACT §S.6's FORBIDDEN case, reproduced as the plausible real bug: a prompt is
# added to the registry by constructing Prompt{...} DIRECTLY with a hardcoded version string, bypassing
# newPrompt — so its Version no longer derives from its Text. It is the 96 KB ledger in miniature: the
# stamp says one thing, the text is another. G-S6b ranges the registry and must catch the mismatch.
#
# NOTE (recorded in REVIEW-SPINE-accept-s6.md): production's store is EMPTY, so G-S6b SKIPS today.
# This mutant is what proves the gate is SOUND — it bites the instant a drifted prompt exists — NOT
# that live coverage exists now. That distinction is the whole of the builder's REPORT H1 handback and
# is answered in the review: the gate is weak-in-production (vacuous while the store is empty), not wrong.
#
# Verified against CODE: a directly-constructed Prompt whose Version ("prompt-v1-sha256:0000...", a
# 16-char stub that CANNOT equal a 64-hex sha256 digest) != VersionOf(Text) is inserted into the map
# in buildRegistry AFTER the newPrompt loop, bypassing the only safe constructor.
set -eu

perl -0pi -e 's/\treturn m\n\}/\tm["drifted"] = Prompt{Name: "drifted", Version: "prompt-v1-sha256:0000000000000000", Text: "You are a grounded analyst. Cite every claim."}\n\treturn m\n}/' api/prompts/prompts.go

if ! grep -qF 'm["drifted"] = Prompt{' api/prompts/prompts.go; then
    echo "g-s6b: the drifted registration was not inserted — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'Version: "prompt-v1-sha256:0000000000000000"' api/prompts/prompts.go; then
    echo "g-s6b: the hardcoded drifted version is not present — refusing" >&2
    exit 1
fi
exit 0
