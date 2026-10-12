#!/usr/bin/env sh
# MUTANT (G-CODEm) — applianceForbiddenPaths drops the appRoot argument from the forbidden set,
# reproducing the app-bundle half of H-code-j's original defect: registering the directory holding the
# running scd executable (or, inside an app bundle, the .app ancestor) as a code workspace is no
# longer refused BY IDENTITY. The registration still 422s today (the mirror's size cap catches the
# 827 MB clone walk downstream) but with the UNRELATED refusal code "over-cap", not "appliance-path" —
# the same proxy failure H-code-j named, now reproduced on the app-root case specifically.
#
# A real ship-able bug: the same kind of silently-dropped append call as the store-root mutant, one
# parameter over.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codem-app-root: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if appRoot != "" {
		forbidden = append(forbidden, appRoot)
	}'''
replacement = '''	// MUTANT g-codem-app-root: appRoot never added to the forbidden set
	_ = appRoot'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codem-app-root: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codem-app-root' "${target}" || { echo "g-codem-app-root: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
