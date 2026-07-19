#!/usr/bin/env sh
# MUTANT (G-L3.4d) — the prompt version is hand-set to a literal instead of derived from the text.
#
# `PromptVersion: prompts.VersionOf(promptText)` becomes a hand-typed `"sc-report-v3"`. This is the
# drift-prone version ledger docs/04 #15 exists to forbid: the logged version no longer tracks the actual
# prompt text the report was produced with, so a prompt edit ships under a stale version and the
# "prompt version logged in every produced envelope" guarantee (docs/00 §3) silently rots. A real,
# extremely common defect (a dev bumps a version string by hand). G-L3.4d must go RED — Producer.PromptVersion
# is a constant, not prompts.VersionOf(promptText).
#
# Two edits: the literal, and removal of the now-unused prompts import — so the result COMPILES and the
# gate goes red on the WRONG VALUE, not on an unused-import build error (that would be red for the wrong
# reason — theatre, docs/04 #3).
#
# Verified against CODE: the checks key on the `PromptVersion:` FIELD construct — the bare string
# `prompts.VersionOf` also appears in a doc comment, and a comment is not evidence (docs/04 #5).
set -eu

perl -pi -e 's/PromptVersion: prompts\.VersionOf\(promptText\),/PromptVersion: "sc-report-v3", \/\/ MUTANT g-l34d/' services/agent/report.go
perl -0pi -e 's/\t"superconductor\/api\/prompts"\n//' services/agent/report.go

if grep -qF 'PromptVersion: prompts.VersionOf' services/agent/report.go; then
    echo "g-l34d: the Producer still derives the version — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'PromptVersion: "sc-report-v3"' services/agent/report.go; then
    echo "g-l34d: the hand-set literal was not written — mutation did not apply" >&2
    exit 1
fi
exit 0
