#!/bin/sh
# g-bus-d-skip-answered-check-removed.sh -- G-BUS-d mutant.
#
# Removes the "already answered" scan before invoking the boss. A real defect shape: an "optimisation"
# pass that inlines the id lookup and drops the guard by accident, or a merge that loses the continue.
# CONTRACT.md §7: a broker that re-derives "already answered" by re-asking the boss (or that just never
# checks) fails the idempotency gate -- the boss-invocation counter must stay 1 across a rerun on a
# fully-answered queue, and it won't once this guard is gone.
set -eu
cd "$(git rev-parse --show-toplevel)"

python3 - <<'PY'
path = "scripts/bus-broker.sh"
old = (
    '    id=$(field "$raw" id)\n'
    '    if is_answered_from_boss "$id" || is_answered_escalate "$id"; then\n'
    '        continue\n'
    '    fi\n'
)
new = '    id=$(field "$raw" id)\n'
src = open(path).read()
if src.count(old) != 1:
    raise SystemExit("g-bus-d-skip-answered-check-removed: expected exactly one occurrence of the anchor, found %d" % src.count(old))
open(path, "w").write(src.replace(old, new, 1))
PY

if grep -n 'is_answered_from_boss "\$id" || is_answered_escalate "\$id"' scripts/bus-broker.sh > /dev/null; then
    echo "g-bus-d-skip-answered-check-removed: mutation did not apply (guard still present)" >&2
    exit 1
fi
exit 0
