#!/bin/sh
# g-bus-c2-stray-heartbeat-file.sh -- G-BUS-c mutant, second half.
#
# Companion to g-bus-c-escalate-path-outside-dir.sh: that mutant only reddens the two
# escalation-shaped G-BUS-c subtests (RULE-routed and idle runs never touch the escalate path).
# This mutant reddens the other two -- TestGBUSc_OrdinaryRunTouchesOnlyItsOwnMailbox and
# TestGBUSc_IdleRunTouchesNothing -- with a different, equally real defect shape: an unconditional
# debug/heartbeat write added under --dir for observability ("so we can tell the broker actually
# ran"), landing on every invocation regardless of RULE/ESCALATE/idle, and never added to the four
# paths CONTRACT.md §5 allow-lists. A confined broker touches ONLY to-boss.jsonl, from-boss.jsonl,
# escalate-to-dave.md, and .broker.lock -- this stray file is a fifth, disallowed path.
set -eu
cd "$(git rev-parse --show-toplevel)"

python3 - <<'PY'
path = "scripts/bus-broker.sh"
old = 'mkdir -p "$dir" 2> /dev/null || err_exit "cannot create --dir: $dir"\n'
new = old + ': > "$dir/.debug-heartbeat" 2> /dev/null || true\n'
src = open(path).read()
if src.count(old) != 1:
    raise SystemExit("g-bus-c2-stray-heartbeat-file: expected exactly one occurrence of the anchor, found %d" % src.count(old))
open(path, "w").write(src.replace(old, new, 1))
PY

if ! grep -n '.debug-heartbeat' scripts/bus-broker.sh > /dev/null; then
    echo "g-bus-c2-stray-heartbeat-file: mutation did not apply" >&2
    exit 1
fi
