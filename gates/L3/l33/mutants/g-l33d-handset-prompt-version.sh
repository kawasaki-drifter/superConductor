#!/usr/bin/env sh
# MUTANT (G-L3.3d) — the prompt version is hand-set to a literal instead of derived from the text.
#
# `PromptVersion: prompts.VersionOf(promptText)` becomes a hand-typed `"sc-answer-v3"`. This is the
# drift-prone version ledger docs/04 #15 exists to forbid: the logged version no longer tracks the
# actual prompt text the answer was produced with, so a prompt edit ships under a stale version and
# S.6's "prompt version logged in every answer" guarantee silently rots. A real, extremely common
# defect (a dev bumps a string by hand). G-L3.3d must go RED — Producer.PromptVersion is a constant,
# not prompts.VersionOf(promptText).
#
# Two edits: the literal, and removal of the now-unused prompts import — so the result COMPILES and
# the gate goes red on the WRONG VALUE, not on an unused-import build error (that would be red for
# the wrong reason — theatre, docs/04 #3).
#
# Verified against CODE: the Producer field no longer derives the version, and the hand-set literal
# is present. The checks key on the `PromptVersion:` FIELD construct — the bare string
# `prompts.VersionOf` also appears in a doc comment, and a comment is not evidence (docs/04 #5).
set -eu

perl -pi -e 's/PromptVersion: prompts\.VersionOf\(promptText\),/PromptVersion: "sc-answer-v3", \/\/ MUTANT g-l33d/' services/agent/answer.go
perl -0pi -e 's/\t"superconductor\/api\/prompts"\n//' services/agent/answer.go

if grep -qF 'PromptVersion: prompts.VersionOf' services/agent/answer.go; then
    echo "g-l33d: the Producer still derives the version — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'PromptVersion: "sc-answer-v3"' services/agent/answer.go; then
    echo "g-l33d: the hand-set literal was not written — mutation did not apply" >&2
    exit 1
fi
exit 0
