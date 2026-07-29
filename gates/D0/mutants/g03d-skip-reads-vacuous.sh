#!/usr/bin/env sh
# MUTANT (G0.3d) — the runner stops distinguishing "the gate observed nothing" from "the gate observed
# the mutation and did not care".
#
# The second half of OPEN-FINDINGS 24RUN-P1, reproduced: a gate whose selected tests all SKIP is read as
# a normal green run, so it is reported VACUOUS (before) or counted (after). Measured by the prover in a
# throwaway clone lacking the gitignored operator loadout — the exact clone the project's own rule
# ("prove a new harness in a throwaway clone") tells the reviewer to work in — TestG13h/TestG13i were
# `--- SKIP` and the runner said "GREEN … the gate is VACUOUS". A machine's missing ingredient reads as
# a defective gate, and the reviewer is sent to fix a gate that is fine.
#
# Both skip classifications go, because they are one defect: the runner no longer treats a skip as an
# absence of observation. `ran -eq 0` cannot backstop either — a t.Skip emits `=== RUN` like any test.
#
# Touches a TRACKED non-gate file (scripts/mutants.sh). Verifies against CODE, not comments.
set -eu

nb="$(grep -c 'base_verdict="UNREACHABLE"' scripts/mutants.sh)"
np="$(grep -c '\[ "${post_pass}" -eq 0 \] && \[ "${post_skip}" -gt 0 \]' scripts/mutants.sh)"
if [ "${nb}" -ne 1 ] || [ "${np}" -ne 1 ]; then
    echo "g03d-skip-reads-vacuous: expected exactly 1 baseline-UNREACHABLE classification (found ${nb})" >&2
    echo "                         and 1 post-mutation skip guard (found ${np}) in scripts/mutants.sh." >&2
    echo "                         The skip handling has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's#base_verdict="UNREACHABLE"#base_verdict="GREEN"#' scripts/mutants.sh
perl -0pi -e 's#\[ "\$\{post_pass\}" -eq 0 \] && \[ "\$\{post_skip\}" -gt 0 \]#false#' scripts/mutants.sh

if grep -q 'base_verdict="UNREACHABLE"' scripts/mutants.sh; then
    echo "g03d-skip-reads-vacuous: the baseline UNREACHABLE classification survived" >&2
    exit 1
fi
if grep -q '\[ "${post_pass}" -eq 0 \] && \[ "${post_skip}" -gt 0 \]' scripts/mutants.sh; then
    echo "g03d-skip-reads-vacuous: the post-mutation skip guard survived" >&2
    exit 1
fi
exit 0
