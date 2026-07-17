#!/usr/bin/env sh
# MUTANT (G-S6c) — SILENT EMPTY PROMPT: Get stops refusing unknown names.
#
# docs/04 #3 (a name pointing at nothing) at the most dangerous spot — the instruction the model
# actually runs. The not-found guard `if !ok` becomes the always-false `if ok && !ok`, so an unknown
# name skips the error return and falls through to `return p, nil` with p the ZERO Prompt: a blank
# instruction handed back as if it were real, with a nil error. `ok`, `p` and `fmt` all stay
# referenced, so this is a behaviour change, not a build break. G-S6c must go RED; G-S6a/b untouched.
#
# Verified against CODE: the not-found guard in Get is a constant-false contradiction, so the error
# return is unreachable and unknown names return the zero Prompt with a nil error.
set -eu

perl -0pi -e 's/\tif !ok \{/\tif ok && !ok {/' api/prompts/prompts.go

if ! grep -qF 'if ok && !ok {' api/prompts/prompts.go; then
    echo "g-s6c: the not-found guard was not disabled — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'unknown prompt' api/prompts/prompts.go; then
    echo "g-s6c: the error branch is gone entirely — over-mutated, refusing" >&2
    exit 1
fi
exit 0
