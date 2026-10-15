#!/usr/bin/env sh
# MUTANT (G-CODEak, D-14, 24CODE-P40) — removes the MaxTokens field from both chatRequest's type
# definition and Turn's literal, so the outbound JSON body carries no max_tokens key at all — the exact
# pre-fix shape `24CODE-P40` was filed against. Reproduces run-1's own measured failure mode: an engine
# whose decode never emits EOS then holds the appliance's single inference slot indefinitely, because no
# request ever told it where to stop.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeak-drop-max-tokens.sh
set -eu

target=services/inference/ollama.go
if [ ! -f "${target}" ]; then
    echo "g-codeak-drop-max-tokens: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
field_anchor = '\tMaxTokens      int            `json:"max_tokens"`\n'   # re-anchored 2026-10-15 (D-C16 merge: gofmt realigned the struct)
literal_anchor = "\t\tMaxTokens:       maxTurnTokens,\n"
with open(path) as f:
    src = f.read()
if src.count(field_anchor) != 1:
    print("g-codeak-drop-max-tokens: field anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
if src.count(literal_anchor) != 1:
    print("g-codeak-drop-max-tokens: literal anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(field_anchor, "\t// MUTANT g-codeak-drop-max-tokens: MaxTokens field removed\n", 1)
src = src.replace(literal_anchor, "\t\t// MUTANT g-codeak-drop-max-tokens: MaxTokens literal removed\n", 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeak-drop-max-tokens' "${target}")" = "2" ] || { echo "g-codeak-drop-max-tokens: expected 2 markers (field + literal) — mutation did not fully apply" >&2; exit 1; }
exit 0
