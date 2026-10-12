#!/usr/bin/env sh
# MUTANT (G-CODEb) — a `stage` event carries a tool's raw outcome text instead of the closed vocabulary.
#
# The pre-named acceptance mutant (CONTRACT.md "Mutants"): echo free text into a `stage`/`tool` event.
# emit() stamps every completed tool's `stage` event from stageOf(ev.Tool) (the closed vocabulary
# {planning,reading,editing,checking,result}); swap that for ev.Outcome — the tool's own raw outcome
# string ("ok", or an error message straight out of python/the jail on failure). A real ship-able bug:
# a "helpful" developer surfaces the tool's own status text on the stage event instead of the fixed
# vocabulary, exactly the free-text leak C10/G-CODEb exist to catch.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeb: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

perl -0pi -e 's/\t\tsw\.codeStage\(stageOf\(ev\.Tool\)\)\n/\t\tsw.event("stage", map[string]string{"stage": ev.Outcome}) \/\/ MUTANT g-codeb: free text, not closed vocab\n/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'MUTANT g-codeb' "${target}"; then
    echo "g-codeb: the free-text-stage substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
