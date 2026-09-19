#!/bin/sh
# guard-commit.sh — PreToolUse hook (Bash). When the command is a `git commit`, the tripwire suite and
# the model-lineage census run FIRST; a red blocks the commit and hands the session the failure. This
# converts CLAUDE.md's "run after EVERY commit" from discipline into mechanism — under autonomy
# (docs/00 §6, 2026-09-19) nobody is standing behind the session to notice a skipped check.
# `just tripwire` already runs the citation census first and aborts on red.
# Exit 0 allows; exit 2 blocks. CONDUCTOR_OVERRIDE=1 is the operator's interactive bypass.
set -u
[ "${CONDUCTOR_OVERRIDE:-0}" = "1" ] && exit 0

payload=$(cat)
cmd=$(printf '%s' "${payload}" | python3 -c 'import sys,json
try:
    d=json.load(sys.stdin); print(d.get("tool_input",{}).get("command",""))
except Exception:
    print("")')
case "${cmd}" in
*git\ commit*) : ;;
*) exit 0 ;;
esac

self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
root=$(CDPATH= cd -- "${self_dir}/../.." && pwd)
cd "${root}" || exit 2

out=$(sh scripts/lineage.sh --check 2>&1)
if [ $? -ne 0 ]; then
    printf 'BLOCKED by guard-commit: the model-lineage census is red — fix before committing.\n%s\n' "${out}" >&2
    exit 2
fi
out=$(just tripwire 2>&1)
if [ $? -ne 0 ]; then
    printf 'BLOCKED by guard-commit: the tripwire suite is red — fix before committing. Tail:\n%s\n' "$(printf '%s' "${out}" | tail -15)" >&2
    exit 2
fi
exit 0
