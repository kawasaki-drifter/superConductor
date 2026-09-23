#!/usr/bin/env sh
# MUTANT (G-EV7-b) — CONTRACT.md §9(c): the backgrounded eval must be put in its OWN process group so a
# whole-group kill (the same mechanism `services/sandbox.killGroup` uses for ordinary job teardown)
# cannot reach it. Drops the `set -m` line that gives the background job its own, freshly-allocated
# pgid under bash job control -- the exact mechanism `38e4158d6` landed for `D-23`. With it gone, the
# backgrounded `sh -c '...' &` inherits THIS shell's process group again, so
# TestGEV7_SurvivesGroupKill's group-wide SIGKILL takes the eval down with the starting shell, same as
# before the fix. Verified by hand (direct edit + go test) before this file was written.
set -eu

name="g-ev7-b-group-kill-isolation-removed"
dir="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
f="scripts/eval-run.sh"
[ -f "${f}" ] || { echo "${name}: ${f} missing" >&2; exit 1; }

before="$(cat "${dir}/${name}.before.txt")"
after="$(cat "${dir}/${name}.after.txt")"

count=$(python3 -c '
import sys
data = open(sys.argv[1]).read()
print(data.count(sys.argv[2]))
' "${f}" "${before}")
if [ "${count}" != "1" ]; then
    echo "${name}: anchor found ${count} time(s), want 1 -- ROTTED" >&2
    exit 1
fi

python3 -c '
import sys
path, before, after = sys.argv[1], sys.argv[2], sys.argv[3]
data = open(path).read()
open(path, "w").write(data.replace(before, after, 1))
' "${f}" "${before}" "${after}"

grep -qF "MUTANT ${name}" "${f}" || { echo "${name}: marker absent" >&2; exit 1; }
sh -n "${f}" || { echo "${name}: mutated script fails sh -n syntax check" >&2; exit 1; }
echo "${name}: applied and syntax-checks clean"
