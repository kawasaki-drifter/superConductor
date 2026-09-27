#!/bin/sh
# g-bus-e-stale-lock-reclaim-removed.sh -- G-BUS-e mutant.
#
# Removes the staleness reclaim path in lock_acquire: once mkdir fails because the lock dir already
# exists, the mutant always reports LOCKED, regardless of whether the recorded holder is still alive.
# A real defect shape: someone "hardens" the lock by dropping what looks like a race-prone retry
# without noticing it was the ONLY path that ever frees a lock abandoned by a killed process. After
# this mutant, a SIGKILLed holder's lock directory is never reclaimed -- CONTRACT.md §8's "a fresh
# invocation can acquire it within 5s" becomes permanently false.
set -eu
cd "$(git rev-parse --show-toplevel)"

python3 - <<'PY'
path = "scripts/bus-broker.sh"
old = (
    '    if [ -n "$holder" ] && kill -0 "$holder" 2> /dev/null; then\n'
    '        return 1 # genuinely held by a live process\n'
    '    fi\n'
    '    # Stale (holder dead, or the lock dir exists with no/blank pid file) -- reclaim once and retry.\n'
    '    rm -rf "$lockdir" 2> /dev/null\n'
    '    if mkdir "$lockdir" 2> /dev/null; then\n'
    '        echo $$ > "$lockdir/pid" 2> /dev/null\n'
    '        return 0\n'
    '    fi\n'
    '    return 1 # lost the race to reclaim -- treat as locked; a later invocation can retry\n'
)
new = '    return 1 # lock held (staleness reclaim removed by mutant)\n'
src = open(path).read()
if src.count(old) != 1:
    raise SystemExit("g-bus-e-stale-lock-reclaim-removed: expected exactly one occurrence of the anchor, found %d" % src.count(old))
open(path, "w").write(src.replace(old, new, 1))
PY

if ! grep -n 'staleness reclaim removed by mutant' scripts/bus-broker.sh > /dev/null; then
    echo "g-bus-e-stale-lock-reclaim-removed: mutation did not apply" >&2
    exit 1
fi
