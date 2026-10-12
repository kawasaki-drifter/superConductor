#!/usr/bin/env sh
# PROBE MUTANT (G-CODEf) — mark the capability exercised inside tool-dispatch, not after Finished:true.
#
# The pre-named acceptance mutant (CONTRACT.md "Mutants"). Moves the "code" capability's Invoke call
# from the `if result.Finished && e.reg != nil` gate (after the loop) into `emit` itself, so it fires
# on the run_check tool event regardless of whether the turn ever reaches Final.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codef-early-mark.sh
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codef: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

perl -0pi -e 's/(\t\tif ev\.Tool == "run_check" \{\n\t\t\tchecks = append\(checks, codeagent\.NewCheckSummary\(codeagent\.CheckID\(""\), ev\.Outcome, ev\.Outcome\)\)\n\t\t\}\n)/$1\t\tif ev.Tool == "run_check" \&\& e.reg != nil { _, _ = e.reg.Invoke(ctx, "code", nil) } \/\/ MUTANT g-codef: marked during dispatch\n/' "${target}"

if ! grep -q 'MUTANT g-codef' "${target}"; then
    echo "g-codef: the early-mark substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
