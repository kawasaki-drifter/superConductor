#!/usr/bin/env sh
# MUTANT (G0.2g) — the prover guard is narrowed back to STAGED paths only, and an untracked gate file
# walks past on plain ASCII.
#
# THIS IS A DIFFERENT DEFECT FROM THE RENDERING ONE AND IT SURVIVES ANY FIX TO THE COMPARISON. The
# old site asked `^\s*[AM] +…`, and `??` is neither A nor M. MEASURED at 7d3c9544: a prover that
# writes `gates/D0/plain_test.go` — plain ASCII, nothing exotic anywhere — and simply does not stage
# it is NOT CAUGHT. The file then survives into the next round, where the reviewer stage's
# `git add gates/` three stages up commits it as the reviewer's own work. The question the site was
# asking was wrong as well as the way it was asking it, which is why G0.2g is a separate gate and not
# another arm of G0.2d.
#
# A REAL BUG SOMEONE COULD SHIP: "the guard should look at what's being COMMITTED" is a reasonable
# sentence that produces exactly this. `--staged` is even the mode the pre-commit config declares —
# so this mutation looks like a tidy-up towards consistency, and it silently reopens the channel.
#
# WHAT THIS MUTANT DELIBERATELY PRESERVES: the comparison itself is untouched, so `staged-non-ascii`
# stays GREEN. This is the axis-independence half of the pair with
# g02g-prover-guard-rederives.sh — see that file's note.
#
# Verified against CODE: the bare (worktree-mode) gates_touched call, exactly one occurrence.
set -eu

before='  if gates_touched; then'
n="$(grep -cF "${before}" drive.sh)"
if [ "${n}" -ne 1 ]; then
    echo "g02g-prover-guard-ignores-untracked: expected exactly 1 bare gates_touched call in" >&2
    echo "                                    drive.sh, found ${n}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's{  if gates_touched; then}{  if gates_touched --staged; then # MUTANT g02g-prover-guard-ignores-untracked}' drive.sh

if grep -qF "${before}" drive.sh; then
    echo "g02g-prover-guard-ignores-untracked: the worktree-mode call survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '  if gates_touched --staged; then # MUTANT g02g-prover-guard-ignores-untracked' drive.sh; then
    echo "g02g-prover-guard-ignores-untracked: the --staged call is not present — mutation did not apply" >&2
    exit 1
fi
exit 0
