#!/usr/bin/env sh
# MUTANT (G-EV0-a) — CONTRACT.md §0's exit-code table: a registry that is not valid JSON at HEAD must
# make the runner CANNOT ANSWER (exit 2), not silently proceed. Disables the json_valid check so a
# corrupt registry falls through to EV1's lookup instead of being caught first. Verified by hand
# (direct edit + go test) before this file was written: with the check disabled,
# TestGEV0_UnparseableRegistryCannotAnswer gets exit 1 (REFUSED unregistered) instead of exit 2.
#
# The anchor text lives in sibling .before.txt/.after.txt files rather than an inline heredoc: a
# heredoc nested inside a $(...) whose body contains an unbalanced `)` or `'` is a real shell parser
# hazard (measured on g-ev3/g-ev7's first drafts as literal syntax errors), so every mutant in this
# unit uses the same plain-file pattern for consistency, not just the two that broke.
set -eu

name="g-ev0-a-corrupt-registry-not-checked"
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
