#!/usr/bin/env sh
# MUTANT (G-CODEau, D-17/D-C9, 24CODE-P47) — restores the pre-D-17 behavior: a tool handler error ends
# the whole Turn (`loop.Run` returns early) instead of becoming a role:"tool" reply the loop continues
# past. A real ship-able regression: `H-code-m`'s reproduced shape (an ambiguous `read` call that errors)
# would again kill the entire Code Turn on the FIRST tool error, before a usable call ever lands, exactly
# the defect `24CODE-P47` was filed against.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeau-handler-error-fatal.sh
set -eu

target=services/agent/loop.go
if [ ! -f "${target}" ]; then
    echo "g-codeau-handler-error-fatal: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = (
    '\t\t\terrJSON, marshalErr := json.Marshal(struct {\n'
    '\t\t\t\tError string `json:"error"`\n'
    '\t\t\t}{Error: err.Error()})\n'
    '\t\t\tif marshalErr != nil {\n'
    '\t\t\t\treturn "", fmt.Errorf("agent: tool %q: marshalling error reply: %w", tc.Name, marshalErr)\n'
    '\t\t\t}\n'
    '\t\t\treply = string(errJSON)\n'
)
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeau-handler-error-fatal: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
replacement = (
    '\t\t\t// MUTANT g-codeau-handler-error-fatal: restored pre-D-17 behavior -- returns early instead\n'
    '\t\t\t// of continuing with a role:"tool" reply.\n'
    '\t\t\t_, _ = json.Marshal(struct {\n'
    '\t\t\t\tError string `json:"error"`\n'
    '\t\t\t}{Error: err.Error()})\n'
    '\t\t\treturn "", fmt.Errorf("agent: tool %q: %w", tc.Name, err)\n'
)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeau-handler-error-fatal' "${target}")" = "1" ] || { echo "g-codeau-handler-error-fatal: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
