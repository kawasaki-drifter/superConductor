#!/usr/bin/env sh
# MUTANT (G-CODEe) — an exhausted bounded loop returns silently instead of an honest Finished:false.
#
# RE-ANCHORED (24CODE-P66, reviewer round r87): the original technique (shrink codeMaxSteps 8 -> 2 so
# the honest 3-turn fixture script exhausts before reaching Final) stopped reaching this defect once
# D-C15 added the step-cap backstop (one tool-less turn offered before giving up, G-CODEbk) — for the
# DEFAULT scripted script, any transcript length past its own 1/3 cases falls to its "default: Final"
# branch (cmd/scd/code_gate.go), so the backstop always succeeds now regardless of codeMaxSteps,
# making the shrink technique vacuous (measured, `ops/conductor/SWEEP-CODE-20261015-1728.md`:
# `g-codee-silent-exhaustion.sh: GREEN under mutation`). The gate moved instead
# (`TestCodeExhaustion`, a new standalone Test function, `gates/code/g_code_test.go`): it drives the
# PRE-EXISTING `CODE_GATE_EVALSTRESS` scripted fixture (G-CEVAL-c), which repeats the identical `read`
# call FOREVER regardless of transcript length or whether tools are offered — the one existing
# scripted shape D-C15's backstop genuinely cannot rescue, so no codeMaxSteps shrink is needed at all;
# the real codeMaxSteps=8 bound is exhausted honestly on its own.
#
# The defect itself is unchanged from the original mutant: an early `return` right where today's code
# instead honestly sets Finished=false/Reason and falls through to stamp, record and serve that RESULT
# (C11). The real A4-shaped bug: an exhausted loop's error path returns with NOTHING written to the
# wire — no `result`, no `error`, nothing — rather than the honest incomplete terminal docs/07 requires.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codee-silent-exhaustion.sh
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codee: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

# The defect: return silently on exhaustion instead of serving the honest Finished:false result.
perl -0pi -e 's/(\t\tresult\.Finished = false\n\t\tresult\.Reason = runErr\.Error\(\)\n)/$1\t\treturn \/\/ MUTANT g-codee: silent on exhaustion -- no terminal event at all\n/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q 'MUTANT g-codee' "${target}"; then
    echo "g-codee: the silent-return substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
