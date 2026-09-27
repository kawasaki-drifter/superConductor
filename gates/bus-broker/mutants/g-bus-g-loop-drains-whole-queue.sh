#!/bin/sh
# g-bus-g-loop-drains-whole-queue.sh -- G-BUS-g mutant.
#
# Removes the three "exit 0" statements that end each routing branch inside the main while-loop --
# the mechanism that makes "one invocation processes at most one entry" true. A real defect shape:
# someone "improves throughput" by letting one invocation drain the whole queue instead of returning
# control after one entry, exactly the auto-looping-without-a-scheduler shape the operator's hard
# constraint (CONTRACT.md §9) forbids. After this mutant, a single run answers every pending entry in
# to-boss.jsonl instead of exactly one, and returns IDLE (not ANSWERED) once the queue is drained.
set -eu
cd "$(git rev-parse --show-toplevel)"

python3 - <<'PY'
path = "scripts/bus-broker.sh"
src = open(path).read()

pairs = [
    (
        '        printf \'BUS-BROKER: ANSWERED id=%s route=escalate\\n\' "$pseudo_id"\n'
        '        exit 0\n',
        '        printf \'BUS-BROKER: ANSWERED id=%s route=escalate\\n\' "$pseudo_id"\n',
    ),
    (
        '        printf \'BUS-BROKER: ANSWERED id=%s route=from-boss\\n\' "$id"\n'
        '        exit 0\n',
        '        printf \'BUS-BROKER: ANSWERED id=%s route=from-boss\\n\' "$id"\n',
    ),
    (
        '        printf \'BUS-BROKER: ANSWERED id=%s route=escalate\\n\' "$id"\n'
        '        exit 0\n',
        '        printf \'BUS-BROKER: ANSWERED id=%s route=escalate\\n\' "$id"\n',
    ),
]

for old, new in pairs:
    n = src.count(old)
    if n != 1:
        raise SystemExit("g-bus-g-loop-drains-whole-queue: expected exactly one occurrence of an anchor, found %d for %r" % (n, old))
    src = src.replace(old, new, 1)

open(path, "w").write(src)
PY

# Exactly one 8-space-indented "exit 0" must remain after this mutation: the unrelated `-h|--help`
# case in argument parsing (also 8-space indented). All three in-loop routing exits must be gone.
n_exit0="$(grep -c '^        exit 0$' scripts/bus-broker.sh || true)"
if [ "${n_exit0:-0}" -ne 1 ]; then
    echo "g-bus-g-loop-drains-whole-queue: mutation did not apply as expected (found ${n_exit0:-0} 8-space 'exit 0' lines, want exactly 1 -- the unrelated --help case)" >&2
    exit 1
fi
