#!/usr/bin/env sh
# MUTANT (G-CODEbc widening, 24CODE-P62 item 1) -- reverts windowTranscript's tool-call windowing to
# its PRE-widening shape: every older tool call's ENTIRE Args blob is replaced by a reference, not just
# an "edit" op's own "data" field. This is exactly the regression D-C13's original ruling text warned
# against and r84's widened gate measured live ("the model re-derived the task from a stale pre-edit
# read result because the edit it had already issued was blanked into an unrelated sentence") -- a
# plausible future "simplification" that drops the per-tool branch because "it's simpler to just
# window everything the same way."
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebc-widening-blanks-non-edit-and-edit-metadata.sh
set -eu

target=services/agent/loop.go
if [ ! -f "${target}" ]; then
    echo "g-codebc-widening-blanks-non-edit-and-edit-metadata: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    src = f.read()

anchor = (
    "\t\t\tfor i, tc := range out[ex.assistantIdx].ToolCalls {\n"
    "\t\t\t\tif tc.Name == \"edit\" {\n"
    "\t\t\t\t\ttc.Args = windowEditArgs(tc)\n"
    "\t\t\t\t}\n"
    "\t\t\t\twindowed[i] = tc\n"
    "\t\t\t}\n"
)
if src.count(anchor) != 1:
    print("g-codebc-widening-blanks-non-edit-and-edit-metadata: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)

replacement = (
    "\t\t\tfor i, tc := range out[ex.assistantIdx].ToolCalls {\n"
    "\t\t\t\t// MUTANT g-codebc-widening-blanks-non-edit-and-edit-metadata: every older tool call's\n"
    "\t\t\t\t// entire Args blanked, not just an edit's own \"data\"\n"
    "\t\t\t\ttc.Args = []byte(fmt.Sprintf(`{\"_ref\":\"omitted %s\"}`, tc.ID))\n"
    "\t\t\t\twindowed[i] = tc\n"
    "\t\t\t}\n"
)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codebc-widening-blanks-non-edit-and-edit-metadata' "${target}")" = "2" ] || { echo "g-codebc-widening-blanks-non-edit-and-edit-metadata: expected 2 marker lines -- mutation did not fully apply" >&2; exit 1; }
exit 0
