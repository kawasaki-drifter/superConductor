#!/usr/bin/env sh
# MUTANT (G-CODEbk, D-29, D-C15, 24CODE-P62 third measurement) -- ollamaCodeModel.Turn stops reading
# Message.NoTools, so the step-cap closing turn is sent with the same "tools"/"tool_choice":"auto"
# every ordinary turn carries -- the model is offered a tool to call on the one turn that must force
# it to answer instead. A real shippable regression: a future refactor of the chatReq construction
# that drops the noTools override while leaving the field itself (and the loop's own call site) alone.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebk-notools-ignored.sh
set -eu

target=services/inference/ollama_code.go
if [ ! -f "${target}" ]; then
    echo "g-codebk-notools-ignored: ${target} missing -- D-29 unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if noTools {
		chatReq.Tools = nil
		chatReq.ToolChoice = "none"
	}'''
replacement = '''	// MUTANT g-codebk-notools-ignored: noTools is computed but never acted on.
	_ = noTools'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebk-notools-ignored: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codebk-notools-ignored' "${target}" || { echo "g-codebk-notools-ignored: marker absent -- mutation did not apply" >&2; exit 1; }
exit 0
