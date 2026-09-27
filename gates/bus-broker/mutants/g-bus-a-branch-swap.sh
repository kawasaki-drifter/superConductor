#!/bin/sh
# g-bus-a-branch-swap.sh -- G-BUS-a mutant: swaps which verdict routes where.
#
# A real defect shape: whoever wired the RULE/ESCALATE branch got the comparison backwards during a
# refactor ("if the verdict is RULE, escalate" instead of "route it"). CONTRACT.md §4a requires an
# ordinary RULE verdict to land in from-boss.jsonl ONLY; this mutant makes it land in
# escalate-to-dave.md instead (and, symmetrically, makes an ESCALATE verdict land in from-boss.jsonl --
# which is exactly the property G-BUS-b also exists to catch, from the other direction).
set -eu
cd "$(git rev-parse --show-toplevel)"

python3 - <<'PY'
path = "scripts/bus-broker.sh"
old = '    if [ "$BVERDICT" = "RULE" ]; then\n'
new = '    if [ "$BVERDICT" = "ESCALATE" ]; then\n'
src = open(path).read()
if src.count(old) != 1:
    raise SystemExit("g-bus-a-branch-swap: expected exactly one occurrence of the anchor, found %d" % src.count(old))
open(path, "w").write(src.replace(old, new, 1))
PY

grep -n 'if \[ "\$BVERDICT" = "ESCALATE" \]; then' scripts/bus-broker.sh > /dev/null \
    || { echo "g-bus-a-branch-swap: mutation did not apply" >&2; exit 1; }
