#!/usr/bin/env sh
# MUTANT (G-EV7-a) — CONTRACT.md §9 / docs/design/eval-runner.md's HOLE-1: the registered script must
# run in its own detached process, not synchronously inside `scripts/eval-run.sh`. Drops the trailing
# `&` that backgrounds the inner `sh -c '...'` invocation — the exact "waiting on the eval itself, not
# detaching it" regression this unit exists to prevent. Verified by hand (direct edit + go test) before
# this file was written: with the `&` dropped, TestGEV7_ReturnsPromptlyDespiteSlowEval takes ~8.7s to
# return for an 8s eval instead of returning promptly.
#
# The anchor text lives in sibling .before.txt/.after.txt files, not a heredoc: the anchor line itself
# is the closing single-quote of an inner `sh -c '...'` block, so a heredoc body containing it (an
# unbalanced quote character) is the same nested-$(...) parser hazard as g-ev3's unbalanced-paren case —
# measured here as "syntax error near unexpected token `)'" when this mutant was first written inline.
set -eu

name="g-ev7-a-eval-not-detached"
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
