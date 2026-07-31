#!/usr/bin/env sh
# MUTANT (G0.2g) — the PROVER guard re-derives the comparison. The third site, the one the finding
# did not census.
#
# docs/03 §2 gives the prover the same prohibition as the builder — it may only write findings — and
# drive.sh's prover guard is the only thing enforcing it. This mutation restores the rendering-blind
# comparison at that site: a prover that stages `gates/D0/café_test.go` walks past, and the file
# survives into the NEXT round, where the reviewer stage's `git add gates/` lands it as the
# REVIEWER's own work. The exam then contains a gate nobody in the reviewer role wrote, under the
# reviewer's name.
#
# A REAL BUG SOMEONE COULD SHIP: `:164` was never in 24EXAM-P1's site list — the finding named three
# sites and the census found five. A site that no finding names is the one a later hand re-derives
# without anybody noticing.
#
# WHAT THIS MUTANT DELIBERATELY PRESERVES, and why it matters: the three-character strip means `??`
# records are still seen, so the `untracked-plain` arm stays GREEN under this mutation. That arm is a
# SEPARATE defect on a SEPARATE axis — the question the site asks, not the way it asks it — and it
# has its own mutant, g02g-prover-guard-ignores-untracked.sh. Two mutants because two things can
# break independently; either alone would leave the other axis uncertified.
#
# Verified against CODE: the bare (worktree-mode) gates_touched call, exactly one occurrence.
set -eu

before='  if gates_touched; then'
n="$(grep -cF "${before}" drive.sh)"
if [ "${n}" -ne 1 ]; then
    echo "g02g-prover-guard-rederives: expected exactly 1 bare gates_touched call in drive.sh," >&2
    echo "                             found ${n}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's{  if gates_touched; then}{  if git status --porcelain | sed '"'"'s/^...//'"'"' | grep -q '"'"'^gates/'"'"'; then # MUTANT g02g-prover-guard-rederives}' drive.sh

if grep -qF "${before}" drive.sh; then
    echo "g02g-prover-guard-rederives: the gates_touched call survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g02g-prover-guard-rederives' drive.sh; then
    echo "g02g-prover-guard-rederives: the inline grep is not present — mutation did not apply" >&2
    exit 1
fi
if ! bash -n drive.sh 2>/dev/null; then
    echo "g02g-prover-guard-rederives: the mutated driver is not valid shell" >&2
    exit 1
fi
exit 0
