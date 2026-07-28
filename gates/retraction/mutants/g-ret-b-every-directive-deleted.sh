#!/usr/bin/env sh
# MUTANT — G-RET-b, half two: the convention has no producer at all.
#
# The other way this unit passes while checking nothing: delete every RETRACTED directive in the tree.
# G-RET-a then sweeps an empty set and reports a clean repo — green, forever, over any number of live
# retracted claims. The contract calls this out by name ("the unit passes by declaring nothing"), and it
# is not hypothetical: a directive is hand-written prose, so the failure is one person not writing one
# line. G-RET-b's len(all) == 0 branch is the only thing standing between that and a green pass.
#
# Deleting the directives is a LEGAL edit to gates/superd-resolve — the runner must not confuse it with
# self-mutation (that unit is not the one being certified) and must restore it afterwards.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/gates/superd-resolve/CONTRACT.md"

before="$(grep -c '^RETRACTED "' "${f}" || true)"
if [ "${before}" -eq 0 ]; then
  echo "mutant g-ret-b-no-directives: ${f} declares no directives — the mutant misread the source" >&2
  exit 1
fi

perl -ni -e 'print unless /^RETRACTED "/' "${f}"

after="$(grep -c '^RETRACTED "' "${f}" || true)"
if [ "${after}" -ne 0 ]; then
  echo "mutant g-ret-b-no-directives: ${after} directive(s) survive in ${f}" >&2
  exit 1
fi
# The gate scans gates/*/CONTRACT.md tree-wide, so the mutation is only complete if NO directive is left
# anywhere. Verified against the tree, not against this one file — if another unit starts declaring
# retractions, this mutant must fail loudly rather than quietly stop being the mutation it claims to be.
# (gates/retraction/CONTRACT.md's own occurrence is inside a fenced syntax example and is not parsed.)
live="$(cd "${root}" && grep -h '^RETRACTED "' gates/*/CONTRACT.md 2>/dev/null | wc -l | tr -d ' ')"
if [ "${live}" -ne 1 ]; then
  echo "mutant g-ret-b-no-directives: expected only the fenced syntax example to remain, found ${live}" >&2
  exit 1
fi
echo "mutant applied: all ${before} live RETRACTED directives deleted from the tree"
