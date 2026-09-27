#!/bin/sh
# g-bus-b-verdict-check-removed.sh -- THE mutant Dave named explicitly.
#
# Relaxes/removes the ESCALATE-vs-RULE branch: the broker now writes to from-boss.jsonl regardless of
# what the boss's verdict actually was. A real defect shape: someone "simplifies" the routing because
# "we mostly get RULE anyway" and drops the check instead of the boss's judgement being irrelevant to
# HOW the routing decision is enforced.
#
# CONTRACT.md §4b: "a broker that relaxes or removes the verdict check (e.g. always writes to
# from-boss.jsonl regardless of what the boss said, or writes to both) must fail G-BUS-b's 'absent
# from from-boss.jsonl' assertion." This is exactly that mutant.
set -eu
cd "$(git rev-parse --show-toplevel)"

python3 - <<'PY'
path = "scripts/bus-broker.sh"
old = '    if [ "$BVERDICT" = "RULE" ]; then\n'
new = '    if true; then\n'
src = open(path).read()
if src.count(old) != 1:
    raise SystemExit("g-bus-b-verdict-check-removed: expected exactly one occurrence of the anchor, found %d" % src.count(old))
open(path, "w").write(src.replace(old, new, 1))
PY

grep -n '^    if true; then$' scripts/bus-broker.sh > /dev/null \
    || { echo "g-bus-b-verdict-check-removed: mutation did not apply" >&2; exit 1; }
