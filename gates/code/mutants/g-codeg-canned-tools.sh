#!/usr/bin/env sh
# MUTANT (G-CODEg) — the tool registry is wired but never driven; canned events are fabricated instead.
#
# The pre-named acceptance mutant (CONTRACT.md "Mutants"): "short-circuit run_check/edit to a fixed
# canned event without actually calling RegisterTools's real handlers." RegisterTools still wires the
# REAL tool registry (no import/signature changes), but the agent loop that would dispatch THROUGH it
# is never run — `emit` is called directly with hand-built ToolEvents claiming success, and the
# terminal text is a hardcoded literal. A real ship-able bug: a "fast path" that skips the jail and the
# model entirely while still emitting events that look identical to a genuine run.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeg: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

perl -0pi -e 's/\ttext, runErr := loop\.Run\(ctx, e\.prompt\.Text\+"\\n\\nTask: "\+task\)\n/\t_ = loop \/\/ MUTANT g-codeg: wired, never driven -- canned tool events fabricated instead\n\temit(codeagent.ToolEvent{Tool: "edit", Path: "a.py", Outcome: "ok"})\n\temit(codeagent.ToolEvent{Tool: "run_check", Path: "a.py", Outcome: "ok"})\n\ttext, runErr := "CODE_GATE_DONE", error(nil)\n/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'MUTANT g-codeg' "${target}"; then
    echo "g-codeg: the canned-tools substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
