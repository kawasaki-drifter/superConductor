#!/usr/bin/env sh
# MUTANT (G-EV8-a) — CONTRACT.md §10: an entry's `nondeterministic_note` must appear as a `NOTE:` line
# excusing a byte-for-byte difference between runs. Disables the block that appends it. Verified by
# hand (direct edit + go test) before this file was written: with the NOTE line suppressed,
# TestGEV8_NondeterministicNoteExcusesDifference fails on "no `NOTE: ...` line excusing the
# difference".
set -eu

name="g-ev8-a-note-line-suppressed"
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
