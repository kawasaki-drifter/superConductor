#!/usr/bin/env sh
# MUTANT (G-CODEm) — applianceForbiddenPaths drops the storeRoot argument from the forbidden set,
# reproducing the model-store half of H-code-j's original defect: registering the Ollama model store
# as a code workspace is no longer refused BY IDENTITY. The registration still 422s today (the
# mirror's own size cap catches the 118 GB walk downstream) but with the UNRELATED refusal code
# "over-cap", not "appliance-path" — exactly the proxy failure this gate exists to catch, now measured
# by deleting the fix rather than reasoned about.
#
# A real ship-able bug: a future refactor of applianceForbiddenPaths (e.g. "this argument is unused in
# the common case, let's make it optional and thread it through later") that silently drops one append
# call.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codem-store-root: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if storeRoot != "" {
		forbidden = append(forbidden, storeRoot)
	}'''
replacement = '''	// MUTANT g-codem-store-root: storeRoot never added to the forbidden set
	_ = storeRoot'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codem-store-root: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codem-store-root' "${target}" || { echo "g-codem-store-root: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
