#!/usr/bin/env sh
# MUTANT (G-CODEaf, D-10, 24CODE-P27) — openWorkspace's own checkRunning guard never refuses: an
# operator-started check's real sandboxed subprocess is still writing mirror.Root() directly when a
# POST /v1/code/workspace call supersedes the session, orphaning the directory the check is mid-write
# into. Reproduces 24CODE-P27's own measured defect at this call site.
#
# .gate: the broad TestCode$ anchor, same reasoning every G-CODEad/G-CODEz sibling mutant uses.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codeaf-openworkspace-skips-checkrunning: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if e.checkRunning {
		e.actMu.Unlock()
		return wireCodeWorkspace{}, errCodeCheckRunning
	}'''
replacement = '''	if false { // MUTANT g-codeaf-openworkspace-skips-checkrunning: the checkRunning guard never runs.
		e.actMu.Unlock()
		return wireCodeWorkspace{}, errCodeCheckRunning
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeaf-openworkspace-skips-checkrunning: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codeaf-openworkspace-skips-checkrunning' "${target}" || { echo "g-codeaf-openworkspace-skips-checkrunning: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
