#!/usr/bin/env sh
# MUTANT (G-EV2-a) — CONTRACT.md §3, the `24CONF-P21` fix itself: a working-tree input set that differs
# from (or is absent at) HEAD must be REFUSED uncommitted-input-set, before EV3 and before the script
# runs. Disables the entire HEAD-vs-working-tree comparison. Verified by hand (direct edit + go test)
# before this file was written: with the check disabled, TestGEV2_UntrackedNewInputSetRefused gets
# exit 0 (STARTED) instead of exit 1 (REFUSED uncommitted-input-set) — the exact 24CONF-P21 shape this
# gate exists to make mechanically impossible.
set -eu

name="g-ev2-a-uncommitted-input-not-checked"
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
