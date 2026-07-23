#!/usr/bin/env sh
# MUTANT (G-COMPa) — the computed stamp: the terminal envelope is `computed`, never laundered.
#
# The pre-named acceptance mutant (CONTRACT.md / REPORT-compute.md): relabel the class at the
# envelope-stamping site. The compute pipeline stamps `envelope.Computed`; flip it to `envelope.Measured`
# so an ad-hoc code result reaches the wire dressed as grounded corpus evidence — the one laundering
# docs/00 §3 / S.3 forbid (docs/07 §3: a computed result can never be silently cited as measured).
# envelope.New does NOT tie Computation->Computed (it only rejects an unknown/zero class, api/envelope), so
# `Measured` is a VALID class and the mutation produces a genuinely mislabelled envelope on the wire —
# exactly the defect G-COMPa exists to catch. A real ship-able bug: one wrong constant at the stamp site.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/compute   (livegate: real sandbox + python3)
set -eu

target=cmd/scd/compute.go
if [ ! -f "${target}" ]; then
    echo "g-compa: ${target} missing — COMPUTE unbuilt." >&2
    exit 1
fi

# Flip the class argument to envelope.New from Computed to Measured (Kind stays Computation).
perl -0pi -e 's/envelope\.Computation, envelope\.Computed/envelope.Computation, envelope.Measured/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'envelope.Computation, envelope.Measured' "${target}"; then
    echo "g-compa: the launder-to-measured substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
