#!/usr/bin/env sh
# MUTANT (G-CODEa) — a draft `token` event leaks onto the wire before the terminal.
#
# The pre-named acceptance mutant (CONTRACT.md "Mutants"): stream a `token` event. C10 forbids CODE
# from ever carrying a draft on the wire — the exact laundering the B6 ruling already forbids for
# Ask/Report, restated for this new verb. A real ship-able bug: a developer wires a "progress preview"
# event straight from the task text, forgetting CODE has no token channel at all.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codea: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

perl -0pi -e 's/(\tsw\.codeStage\(stagePlanning\)\n)\n(\tvar checks \[\]codeagent\.CheckSummary)/$1\n\tsw.event("token", map[string]string{"token": task}) \/\/ MUTANT g-codea: a draft leaks onto the wire\n\n$2/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'MUTANT g-codea' "${target}"; then
    echo "g-codea: the token-leak substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
