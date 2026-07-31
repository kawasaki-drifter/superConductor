#!/usr/bin/env sh
# MUTANT (G0.3r2) — the DRIVER re-derives the narrow question inline instead of asking the runner
# the widened one. The wiring observer's tooth.
#
# WHY THIS GATE IS NOT SUBSUMED BY G0.3r, AND WHY THIS MUTANT IS THE PROOF OF THAT. A detector that
# answers correctly behind a flag drive.sh never calls is the A03 / 24HOME-P1 shape — a declared
# wire with no wiring observer — and this unit has recorded that failure three times. G0.3r observes
# the runner; only G0.3r2 observes that the loop asks it. Under this mutation exam_residue is
# UNTOUCHED and still perfectly correct: every arm of G0.3r stays green, and the loop still walks
# straight into a round on top of a buried mutation.
#
# A REAL BUG SOMEONE COULD SHIP, and it is the code that was actually there: `git log -1 --format=%s`
# and a prefix test on HEAD's subject is the obvious way to write this guard, it is what the sibling
# guard eleven lines up does with the branch NAME, and it is what --exam-clear itself still does
# (24RUN-P13). It stops a residue AT HEAD — so it looks like it works, and G0.3q2 stays green under
# it. What it cannot see is the residue that an in-round commit has already buried, which is the
# state the loop actually reaches, every round, automatically.
#
# WHICH ARM. buried-residue reds; ordinary-history stays green, because a guard that stops on every
# history is not a guard and the mutant must not be able to claim its red from that. G0.3q2's two
# arms (residue-head, ordinary-head) both stay green under it — measured — which is precisely the
# statement that the narrow question is not the property. Verified one arm at a time.
#
# Verified against CODE: the driver's call into the runner plus its status capture, exactly one
# occurrence. BOTH LINES ARE REPLACED TOGETHER ON PURPOSE: leaving `residue_rc=$?` behind would make
# it read the exit status of the inlined `case` (always 0), which reds G0.3q2 as well and would let
# this mutant claim a red it has not earned.
set -eu

f=drive.sh
before='  residue_out="$(sh scripts/mutants.sh --exam-residue 2>&1)"
  residue_rc=$?'
after='  residue_out="$(git log -1 --format=%s 2>/dev/null)" # MUTANT g03r2-driver-asks-the-narrow-question
  case "$residue_out" in "temp-mutant "*) residue_rc=1 ;; *) residue_rc=0 ;; esac'

n="$(grep -cF 'residue_out="$(sh scripts/mutants.sh --exam-residue 2>&1)"' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g03r2-driver-asks-the-narrow-question: expected exactly 1 call to --exam-residue in the" >&2
    echo "                                       round-start guard, found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

# The literal CALL, not the string `--exam-residue`: that also appears in the WARNING text eleven
# lines below, which this mutation deliberately leaves alone. A post-check that matched the bare
# flag would report "did not apply" over a mutation that applied perfectly — a self-check fooled by
# a message, which is how one of this project's first three mutants was broken.
if grep -qF 'residue_out="$(sh scripts/mutants.sh --exam-residue 2>&1)"' "${f}"; then
    echo "g03r2-driver-asks-the-narrow-question: the driver still asks the runner — mutation did not apply" >&2
    exit 1
fi
if grep -qF 'residue_rc=$?' "${f}"; then
    echo "g03r2-driver-asks-the-narrow-question: the runner's status capture survived, so residue_rc" >&2
    echo "                                       still comes from the runner — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03r2-driver-asks-the-narrow-question' "${f}"; then
    echo "g03r2-driver-asks-the-narrow-question: the inlined subject test is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
