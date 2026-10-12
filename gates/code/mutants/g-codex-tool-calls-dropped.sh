#!/usr/bin/env sh
# MUTANT (G-CODEx, C9, 24CODE-P16 ruling 3) — streamTask never stamps result.ToolCalls, so the
# recorded row's "tool_calls" field decodes empty (nil) regardless of how many tool calls the
# task actually made. Independent of g-codex-task-dropped.sh — Task and ToolCalls are two
# unrelated fields populated by two unrelated lines; either can regress without the other.
#
# A real ship-able bug: the mirror image of g-codex-task-dropped.sh — a refactor drops the
# ToolCalls assignment specifically (e.g. while "cleaning up" the two adjacent lines) and keeps
# the Task one.
#
# .gate: the narrow subtest name, matching g-codex-task-dropped.sh's own reasoning.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codex-tool-calls-dropped: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	result.Task = task // C9, 24CODE-P16 ruling 3: the operator's own request text, record-only.
	result.ToolCalls = toolCalls'''
replacement = '''	result.Task = task // C9, 24CODE-P16 ruling 3: the operator's own request text, record-only.
	_ = toolCalls // MUTANT g-codex-tool-calls-dropped: result.ToolCalls is never stamped.'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codex-tool-calls-dropped: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codex-tool-calls-dropped' "${target}" || { echo "g-codex-tool-calls-dropped: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
