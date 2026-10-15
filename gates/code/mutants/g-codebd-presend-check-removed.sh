#!/usr/bin/env sh
# MUTANT (G-CODEbd, D-23, D-C13, 24CODE-P57) -- reproduces the regression the pre-send context
# bound exists to catch: Turn's budget check (estimateTranscriptTokens vs. contextBudgetTokens) is
# dropped and the oversized request is sent straight to the engine, unexamined -- the prover's own
# named worst case (pass 21): a silent front-truncation that could drop the original task message
# with no error signal at all. estimateTranscriptTokens/contextBudgetTokens are left completely
# intact and still compile; only the one call site inside Turn that actually refuses pre-send is
# deleted. A real ship-able bug: a future refactor of Turn's opening lines (e.g. reordering the
# D-16 native-tool-calling setup) that drops this guard clause along with whatever sat next to it.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebd-presend-check-removed.sh
set -eu

target=services/inference/ollama_code.go
if [ ! -f "${target}" ]; then
    echo "g-codebd-presend-check-removed: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''\tif est := estimateTranscriptTokens(transcript); est > contextBudgetTokens {
\t\treturn agent.Step{}, fmt.Errorf("inference: request would exceed the context budget (%d est. tokens > %d)", est, contextBudgetTokens)
\t}

'''
replacement = "\t// MUTANT g-codebd-presend-check-removed: pre-send budget check deleted.\n\n"
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebd-presend-check-removed: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codebd-presend-check-removed' "${target}")" = "1" ] || { echo "g-codebd-presend-check-removed: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
