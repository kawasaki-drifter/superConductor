#!/usr/bin/env sh
# MUTANT (G-CODEaq, D-21, 24CODE-P54) — ollamaCodeModel.Turn stops setting cm.ToolCalls from the
# transcript's own ToolCalls entries, so an Assistant turn that IS a tool-call request reaches the
# wire with an empty "tool_calls" array even though agent.Loop.Run recorded the real call. The
# mirror image of g-codeaq-wire-drops-toolcallid.sh: that one drops the REPLY half of the pairing,
# this one drops the REQUEST half -- independent lines, either can regress without the other. A
# real ship-able bug: the `if len(t.ToolCalls) > 0 { ... }` block silently no-ops (e.g. a stray
# early `continue` added while debugging, left in by mistake).
#
# .gate: the wire-pairing round-trip test.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeaq-wire-drops-toolcalls-echo.sh
set -eu

target=services/inference/ollama_code.go
if [ ! -f "${target}" ]; then
    echo "g-codeaq-wire-drops-toolcalls-echo: ${target} missing — D-21 unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\t\t\tcm.ToolCalls = wire\n'
replacement = '\t\t\t_ = wire // MUTANT g-codeaq-wire-drops-toolcalls-echo: cm.ToolCalls never assigned.\n'
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeaq-wire-drops-toolcalls-echo: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeaq-wire-drops-toolcalls-echo' "${target}" || { echo "g-codeaq-wire-drops-toolcalls-echo: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
