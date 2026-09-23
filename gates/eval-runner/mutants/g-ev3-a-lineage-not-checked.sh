#!/usr/bin/env sh
# MUTANT (G-EV3-a) — CONTRACT.md §4: every tag in a registered entry's models[] must clear the REAL
# scripts/lineage.sh census. Disables the case arm that turns lineage.sh's exit 1 into a refusal, so an
# excluded-lineage model is treated the same as a clean one. Verified by hand (direct edit + go test)
# before this file was written: with this disabled, TestGEV3_ExcludedLineageRefused gets exit 0
# (STARTED) instead of exit 1 (REFUSED excluded-lineage) for qwen3:14b, a real excluded family.
#
# The anchor text lives in sibling .before.txt/.after.txt files, not a heredoc: a heredoc nested inside
# a $(...) whose body contains an unbalanced `)` (the `case`/`esac` arms below each have one) is a real
# shell parser hazard — measured here as a literal "syntax error near unexpected token `;;'" when this
# mutant was first written with the anchor inline.
set -eu

name="g-ev3-a-lineage-not-checked"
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
