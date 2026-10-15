#!/usr/bin/env sh
# MUTANT (G-CODEao, D-15/D-C6, 24CODE-P44) — reverts maxTurnTokens from 16384 back to D-14's original
# 2048, the exact pre-fix value `24CODE-P44` was filed against. A real ship-able regression: 2048 was
# sized off the gates' own NON-REASONING scripted corpus (D-14's arithmetic), never against a pinned
# HIGH reasoning level's own chain-of-thought token cost (G-CODEan's own fix) — reverting it silently
# starves every real Turn call of output budget the moment reasoning is pinned on, with no error
# anywhere else in this tree able to see it.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeao-undersized-budget.sh
set -eu

target=services/inference/ollama.go
if [ ! -f "${target}" ]; then
    echo "g-codeao-undersized-budget: ${target} missing." >&2
    exit 1
fi

anchor='const maxTurnTokens = 16384'
if [ "$(grep -cF "${anchor}" "${target}")" != "1" ]; then
    echo "g-codeao-undersized-budget: anchor not found exactly once -- rotted" >&2
    exit 1
fi

perl -pi -e 's/\Qconst maxTurnTokens = 16384\E/const maxTurnTokens = 2048 \/\/ MUTANT g-codeao-undersized-budget: reverted below the 8192 floor/' "${target}"

grep -qF 'MUTANT g-codeao-undersized-budget' "${target}" || { echo "g-codeao-undersized-budget: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
