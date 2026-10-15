#!/usr/bin/env sh
# MUTANT (G-CODEbh, 24CODE-P60) -- disables scPreamble's sys.path.insert(0, mirrorRoot) line, the
# whole fix for property (a): with the mirror root never added to the import path, a checked file's
# own `from sibling import x` (where "sibling" is a real module sitting right next to it in the
# mirror) raises ModuleNotFoundError again -- the exact pre-fix defect this gate exists to close. A
# real ship-able regression: a future edit to scPreamble that reorders/guards the insert and
# accidentally short-circuits it, trusting the preamble's other lines alone.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebh-no-syspath-insert.sh
set -eu

target=services/codeagent/check.go
if [ ! -f "${target}" ]; then
    echo "g-codebh-no-syspath-insert: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''import sys

sys.path.insert(0, %s)


def _sc_one_line(s):'''
replacement = '''import sys

pass  # MUTANT-g-codebh-no-syspath-insert: %s never inserted


def _sc_one_line(s):'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebh-no-syspath-insert: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT-g-codebh-no-syspath-insert' "${target}")" = "1" ] || { echo "g-codebh-no-syspath-insert: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
