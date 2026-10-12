#!/usr/bin/env sh
# MUTANT (G-CODEh) — GET /v1/code reports a non-null session even when no workspace is open.
#
# status() correctly gates BOTH `workspace` and `session` behind `if session != nil` today. The
# sharpest observable form of "a status read that lies about workspace/session state" (CONTRACT.md's
# own words for G-CODEh) is a status that unconditionally stamps `session` from `sessionID` regardless
# of whether a session is actually open — e.g. a "helpful" refactor that hoists the session-id read out
# of the nil-guard because "it's just a string, what's the harm." A real ship-able bug: the shell's rail
# would draw its code-surface affordance before any workspace is registered.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeh: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\treturn wireCodeStatus{Serving: serving, Model: model, Workspace: workspace, Session: sessionPtr}'
replacement = (
    '\tid := sessionID // MUTANT g-codeh: session reported even when no session is open\n'
    '\tsessionPtr = &id\n'
    '\treturn wireCodeStatus{Serving: serving, Model: model, Workspace: workspace, Session: sessionPtr}'
)
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeh: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeh' "${target}" || { echo "g-codeh: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
