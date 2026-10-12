#!/usr/bin/env sh
# MUTANT (G-CODEe) — an exhausted bounded loop returns silently instead of an honest Finished:false.
#
# The pre-named acceptance mutant (CONTRACT.md "Mutants"): "let the bounded loop return silently (empty
# body, no event) on exhaustion instead of an honest Finished:false result." The honest fixture script
# (CONTRACT D-2) always completes in 3 turns, so observing the exhaustion branch at all requires
# shrinking the loop's own bound below what the frozen script needs — codeMaxSteps 8 -> 2, so the
# scripted edit+run_check turns consume the whole budget and the loop returns runErr != nil before ever
# reaching the Final step. On top of that genuine exhaustion, add the defect itself: an early `return`
# right where today's code instead honestly sets Finished=false/Reason and falls through to stamp,
# record and serve that RESULT (C11). The real A4-shaped bug: an exhausted loop's error path returns
# with NOTHING written to the wire — no `result`, no `error`, nothing — rather than the honest
# incomplete terminal docs/07 requires.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codee: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

# 1. Shrink the loop's own step bound below the frozen 3-turn fixture script, so THIS run genuinely
#    exhausts instead of reaching Final (the only way to reach the exhaustion branch at all).
perl -0pi -e 's/\tcodeMaxSteps       = 8 /\tcodeMaxSteps       = 2 /' "${target}"

# 2. The defect: return silently on exhaustion instead of serving the honest Finished:false result.
perl -0pi -e 's/(\t\tresult\.Finished = false\n\t\tresult\.Reason = runErr\.Error\(\)\n)/$1\t\treturn \/\/ MUTANT g-codee: silent on exhaustion -- no terminal event at all\n/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'codeMaxSteps       = 2' "${target}"; then
    echo "g-codee: the step-bound shrink did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'MUTANT g-codee' "${target}"; then
    echo "g-codee: the silent-return substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
