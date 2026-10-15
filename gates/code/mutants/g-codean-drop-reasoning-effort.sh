#!/usr/bin/env sh
# MUTANT (G-CODEan, D-15/D-C6, 24CODE-P44) — removes the ReasoningEffort field from both chatRequest's
# type definition and Turn's literal, so the outbound JSON body carries no reasoning_effort key at all —
# the exact pre-fix shape `24CODE-P44` was filed against. A real ship-able regression: C11's model
# review (line 137) is explicit that gpt-oss's published coding scores were reproduced only with a
# pinned reasoning level; dropping the field silently returns every real Turn call to the engine's own
# unset default, with no error and no test anywhere else in this tree able to see it.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codean-drop-reasoning-effort.sh
set -eu

target=services/inference/ollama.go
if [ ! -f "${target}" ]; then
    echo "g-codean-drop-reasoning-effort: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
field_anchor = '\tReasoningEffort string `json:"reasoning_effort,omitempty"`\n'   # re-anchored 2026-10-15 (D-C16 merge took main's omitempty field, 24L38-P3)
literal_anchor = '\t\tReasoningEffort: reasoningEffort,\n'
with open(path) as f:
    src = f.read()
if src.count(field_anchor) != 1:
    print("g-codean-drop-reasoning-effort: field anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
if src.count(literal_anchor) != 1:
    print("g-codean-drop-reasoning-effort: literal anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(field_anchor, "\t// MUTANT g-codean-drop-reasoning-effort: ReasoningEffort field removed\n", 1)
src = src.replace(literal_anchor, "\t\t// MUTANT g-codean-drop-reasoning-effort: ReasoningEffort literal removed\n", 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codean-drop-reasoning-effort' "${target}")" = "2" ] || { echo "g-codean-drop-reasoning-effort: expected 2 markers (field + literal) — mutation did not fully apply" >&2; exit 1; }
exit 0
