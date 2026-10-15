#!/usr/bin/env sh
# MUTANT (G-CODEbi, D-27, 24CODE-P62 item 2) -- reverts all three of wrapperFor's success branches
# back to a bare `sys.exit(0)` with no `print` call, reproducing the exact "a passing check reports
# silence, not success" defect D-27 fixed. A real shippable regression: a future edit to any ONE of
# the three branches ("just clean up the success path") that drops its print call while leaving the
# others' intact would have to be caught per-branch -- this mutant removes all three at once since
# they share no code path, each is an independent place the same defect could reappear.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebi-success-print-removed.sh
set -eu

target=services/codeagent/check.go
if [ ! -f "${target}" ]; then
    echo "g-codebi-success-print-removed: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    src = f.read()

replacements = [
    ('    print("syntax OK: no errors")\n', '    pass  # MUTANT g-codebi-success-print-removed\n'),
    ('        print("ran {}, all passed".format(result.testsRun))\n',
     '        pass  # MUTANT g-codebi-success-print-removed\n'),
    ('    print("ran to completion, exit 0")\n', '    pass  # MUTANT g-codebi-success-print-removed\n'),
]
for old, new in replacements:
    if src.count(old) != 1:
        print(f"g-codebi-success-print-removed: anchor {old!r} not found exactly once -- rotted", file=sys.stderr)
        sys.exit(1)
    src = src.replace(old, new, 1)

with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codebi-success-print-removed' "${target}")" = "3" ] || { echo "g-codebi-success-print-removed: expected 3 marker lines -- mutation did not fully apply" >&2; exit 1; }
exit 0
