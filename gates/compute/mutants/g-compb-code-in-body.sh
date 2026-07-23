#!/usr/bin/env sh
# MUTANT (G-COMPb) — result-not-code: the answer of record (`body`) is the OUTPUT, never the generated code.
#
# The pre-named acceptance mutant: put the generated code in `body` (return Result.Code as the answer)
# instead of the sandboxed run's output. The wire envelope's Body is the answer the app renders; swap it
# from `answer` (the stdout) to `res.Code` (the model's script, which carries the SBX_CODE_MARKER_do_not_leak
# sentinel in its source). The handler then returns the CODE as the answer — the exact defect docs/00 §2 /
# docs/07 §3 forbid ("returns the answer, not the code"). Code may sit in a collapsed display field; it must
# never BE the answer. A real ship-able bug: one field wired to the wrong source string.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/compute   (livegate: real sandbox + python3)
set -eu

target=cmd/scd/compute.go
if [ ! -f "${target}" ]; then
    echo "g-compb: ${target} missing — COMPUTE unbuilt." >&2
    exit 1
fi

# In the terminal wireComputation literal, source Body from the generated code instead of the run output.
perl -0pi -e 's/Body:     answer,/Body:     res.Code,/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'Body:     res.Code,' "${target}"; then
    echo "g-compb: the code-in-body substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
