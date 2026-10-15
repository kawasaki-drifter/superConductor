#!/usr/bin/env sh
# MUTANT (G-CODEbg(b), 24CODE-P61, prover pass 22) -- reverts wrapperFor's PythonUnittest diagnosis
# extraction from the reverse scan (b79's fix, services/codeagent/check.go) back to the bare literal
# last line of the failure text. A real ship-able regression: a future edit that "simplifies" the
# loop back to the one-liner it replaced, on the (wrong) assumption that the exception line is
# always last -- true for a bare-scalar assertEqual, false for any dict/list/multi-line-string one,
# where unittest's own difflib diff block follows the AssertionError line.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebg-unittest-last-line-not-scanned.sh
set -eu

target=services/codeagent/check.go
if [ ! -f "${target}" ]; then
    echo "g-codebg-unittest-last-line-not-scanned: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''    last = ""
    if tb_text.strip():
        for _sc_ln in reversed(tb_text.rstrip().splitlines()):
            if _sc_ln.strip() and _sc_ln[0] not in " +-?":
                last = _sc_one_line(_sc_ln)
                break
'''
replacement = '''    last = _sc_one_line(tb_text.rstrip().splitlines()[-1]) if tb_text.strip() else ""  # MUTANT-g-codebg-unittest-last-line-not-scanned
'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebg-unittest-last-line-not-scanned: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT-g-codebg-unittest-last-line-not-scanned' "${target}")" = "1" ] || { echo "g-codebg-unittest-last-line-not-scanned: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
