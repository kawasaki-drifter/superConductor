#!/usr/bin/env sh
# MUTANT (G-CODEbg(b), 24CODE-P61/P65, prover pass 22, reviewer re-anchor after b86's 24CODE-P65 fix
# 156d9e62a) -- reverts wrapperFor's PythonUnittest diagnosis extraction from the signal-scan (looks
# for the actual "^\w+(Error|Exception):" header line, falling back to the first line only if none is
# found) back to the bare literal last line of the failure text. A real ship-able regression: a future
# edit that "simplifies" the loop back to the one-liner it replaced, on the (wrong) assumption that the
# exception line is always last -- true for a bare-scalar assertEqual, false for any dict/set/list/
# multi-line-string one, where unittest's own mismatch report puts a diff block and/or a bare trailing
# value AFTER (or instead of) the AssertionError line.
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
        lines = tb_text.rstrip().splitlines()
        for _sc_ln in reversed(lines):
            if re.match(r"^\\w+(Error|Exception):", _sc_ln.strip()):
                last = _sc_one_line(_sc_ln.strip())
                break
        if not last:
            last = _sc_one_line(lines[0])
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
