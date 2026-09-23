#!/bin/sh
# guard-paths.sh — PreToolUse hook (Write|Edit|MultiEdit|NotebookEdit). Enforces, mechanically, three
# separations the method used to enforce by prompt discipline (docs/00 §6, 2026-09-19):
#   1. ops/*-evidence/ is frozen history — no session edits it, any role, any mode.
#   2. Conductor roles never hold the constitution pen (docs/00|02|03|04) — amendments are prepared
#      diffs plus a parked decision, exactly the 24l24 precedent (docs/02 was never builder-authorable).
#   3. The dual hand: builder and prover never write gates/**; adjudicator and auditor write only
#      markdown (they rule and report, they do not build).
# The rule is a property of the FILE, not of the tool that writes it (docs/04 #10): the path is resolved
# to the file it names (a `..`, a doubled slash, a symlink, a case-folded spelling reach the same file)
# before it is judged, and every tool that writes a file is in the matcher.
#
# Two modes, one rule table (this file is the only place it lives):
#   (no argument)  the PreToolUse hook: JSON on stdin; exit 0 allows, exit 2 blocks and feeds the reason back.
#   classify       guard-bash.sh's question: NUL-separated repo-relative paths on stdin; prints
#                  `<reason><TAB><path>` NUL-terminated for each one the current role may not write.
# CONDUCTOR_OVERRIDE=1 is the operator's own bypass for interactive surgery — conduct.sh strips it from
# every session it spawns (gates/conductor-rails G-RAIL-e).
set -u
[ "${CONDUCTOR_OVERRIDE:-0}" = "1" ] && exit 0

self_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
root=$(CDPATH= cd -- "${self_dir}/../.." && pwd)
mode="${1:-hook}"

# The program is read with a `while read` loop, not `$(cat <<…)`: /bin/sh on macOS is bash 3.2, which scans a
# heredoc inside a command substitution for backticks and quotes.
PROG=
while IFS= read -r line; do
    PROG="${PROG}${line}
"
done <<'PY'
import json, os, re, sys

mode, root = sys.argv[1], os.path.realpath(sys.argv[2])
conductor = os.environ.get("CONDUCTOR", "0") == "1"
role = os.environ.get("CONDUCTOR_ROLE", "unknown")

CONSTITUTION = {"docs/00-product.md", "docs/02-deliverables.md", "docs/03-method.md", "docs/04-antipatterns.md"}
OUTSIDE_EVIDENCE = re.compile(r"(^|/)ops/[^/]*-evidence/")


def resolve(path, cwd):
    """(rel, full): the FILE `path` names. `rel` is repo-relative and lower-cased (the filesystem folds
    case, macOS default: `GATES/x` is `gates/x`), or None if the file is outside the tree."""
    full = os.path.realpath(path if os.path.isabs(path) else os.path.join(cwd, path))
    low, rlow = full.lower(), root.lower()
    if low == rlow:
        return ".", full
    if low.startswith(rlow + os.sep):
        return low[len(rlow) + 1:], full
    return None, full


def reason(path, cwd):
    """Why the current role may not write `path`, or None."""
    rel, full = resolve(path, cwd)
    if rel == ".":
        return None
    if rel is not None:
        parts = rel.split("/")
        if len(parts) >= 3 and parts[0] == "ops" and parts[1].endswith("-evidence"):
            return "evidence"
    elif OUTSIDE_EVIDENCE.search(full.lower()):
        return "evidence"
    if not conductor:
        return None
    if rel in CONSTITUTION:
        return "constitution"
    if rel == "ops/conductor/decisions-log.md" and role != "adjudicator":
        return "decisions-log"
    if role in ("builder", "prover") and rel is not None and rel.split("/")[0] == "gates":
        return "gates"
    if role in ("adjudicator", "auditor") and not full.lower().endswith(".md"):
        return "markdown-only"
    return None


MESSAGES = {
    "evidence": "BLOCKED by guard-paths: %s is frozen evidence. Editing evidence to green a check falsifies the record. File a finding instead.",
    "constitution": "BLOCKED by guard-paths: %s is a constitution doc, operator-pen only under the delegation. Stage a prepared diff in ops/conductor/prepared-diffs/ and file a D-item (ADDENDUM section 2).",
    "gates": "BLOCKED by guard-paths: role %s never writes gates/** (the dual hand, docs/03). The reviewer lane owns the exam.",
    "markdown-only": "BLOCKED by guard-paths: role %s writes rulings and reports (markdown only), never code or gates.",
    "decisions-log": "BLOCKED by guard-paths: role %s may not write ops/conductor/decisions-log.md (adjudicator-only, D-19, 2026-09-23). File a D-item for the adjudicator lane to rule, or route a non-ruling edit through the operator.",
}


def message(why, path):
    subject = role if why in ("gates", "markdown-only", "decisions-log") else path
    return MESSAGES[why] % subject


if mode == "classify":
    out = []
    for raw in sys.stdin.buffer.read().split(b"\0"):
        if raw:
            p = raw.decode("utf-8", "surrogateescape")
            why = reason(p, root)
            if why:
                out.append(why + "\t" + p)
    sys.stdout.write("".join(o + "\0" for o in out))
    sys.exit(0)

try:
    payload = json.load(sys.stdin)
except Exception as e:
    sys.stderr.write("BLOCKED by guard-paths: cannot read the hook payload (%s). A rail that cannot look must not wave the write through; set CONDUCTOR_OVERRIDE=1 for interactive surgery.\n" % e)
    sys.exit(2)
tin = payload.get("tool_input") or {}
path = tin.get("file_path") or tin.get("notebook_path") or tin.get("path") or ""
if not path:
    sys.exit(0)
why = reason(path, payload.get("cwd") or root)
if why:
    sys.stderr.write(message(why, path) + "\n")
    sys.exit(2)
sys.exit(0)
PY

if [ "${mode}" = "classify" ]; then
    exec python3 -c "${PROG}" classify "${root}"
fi
python3 -c "${PROG}" hook "${root}"
