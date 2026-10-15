#!/usr/bin/env sh
# MUTANT (G-CODEx, C9, 24CODE-P16 ruling 3) — streamTask never stamps result.Task, so the recorded
# row's "task" field decodes empty regardless of what the operator actually asked for. Independent
# of g-codex-tool-calls-dropped.sh (Task and ToolCalls are two unrelated fields on codeagent.Result,
# populated by two unrelated lines in streamTask) — either can regress without the other.
#
# A real ship-able bug: a refactor that renames or restructures streamTask's tail and drops the one
# assignment that stamps the operator's own request text onto the result before it is marshaled
# into the recorded envelope's body.
#
# .gate: the narrow subtest name — GCODEx is self-contained (one task call, decoded a second way),
# the same scope G-CODEu's own narrow .gate pattern already uses for a single-field-focused gate.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codex-task-dropped: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	result.Task = task // C9, 24CODE-P16 ruling 3: the operator's own request text, record-only.
	result.ToolCalls = toolCalls'''
replacement = '''	_ = task // MUTANT g-codex-task-dropped: result.Task is never stamped.
	result.ToolCalls = toolCalls'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codex-task-dropped: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codex-task-dropped' "${target}" || { echo "g-codex-task-dropped: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
