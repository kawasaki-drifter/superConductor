#!/usr/bin/env sh
# MUTANT (G-COMPc) — real execution: the answer carries a value computable ONLY by running the code.
#
# The pre-named acceptance mutant: short-circuit the run — fabricate/echo a fixed answer instead of the
# sandboxed process's stdout. `answer := res.Stdout` becomes a hardcoded string, so the runtime-computed
# marker `COMPUTE_OK total=45` (the literal 45 is NOT in the script source — only range(1,10); its presence
# on the wire is the proof the code EXECUTED) never reaches the answer. This is the stub docs/04 #11/#12
# names: an A03 seam discharged by a lie with a timestamp — a handler that answers WITHOUT invoking the
# sandbox. At the wire the fabricated answer and a skipped run are indistinguishable; G-COMPc observes the
# absence of the executed value. A real ship-able bug: a placeholder answer left in the handler.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/compute   (livegate: real sandbox + python3)
set -eu

target=cmd/scd/compute.go
if [ ! -f "${target}" ]; then
    echo "g-compc: ${target} missing — COMPUTE unbuilt." >&2
    exit 1
fi

# Replace the OK-path answer (the run's stdout) with a fabricated constant. The `:=` anchors this to the
# initial assignment (line ~155), NOT the non-OK-branch `answer = res.Stdout + ...` which uses `=`.
perl -0pi -e 's/\tanswer := res\.Stdout\n/\tanswer := "stubbed answer"\n/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'answer := "stubbed answer"' "${target}"; then
    echo "g-compc: the fake-run substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
