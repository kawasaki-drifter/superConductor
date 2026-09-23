#!/usr/bin/env sh
# MUTANT (G-EV5-a) — CONTRACT.md §7: writes new evidence only. Disables the pre-existing-file/symlink
# check so a run against an already-taken --out path proceeds and overwrites it. Verified by hand
# (direct edit + go test) before this file was written: with this disabled,
# TestGEV5_ExistingFileRefused gets exit 0 (STARTED) and the pre-existing evidence file is
# overwritten, instead of exit 1 (REFUSED out-exists) with the file left untouched.
set -eu

name="g-ev5-a-existing-file-not-checked"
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
