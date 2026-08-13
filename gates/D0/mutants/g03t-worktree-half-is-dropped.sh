#!/usr/bin/env sh
# MUTANT (G0.3t) — the detector's UNION is narrowed back to HISTORY-ONLY, dropping the worktree half.
#
# 24EXAM-P5's fix makes exam_residue answer over the UNION of history and worktree residue. This mutation
# is the exact regression the finding is about, wearing a "simplification" disguise: it drops the
# er_worktree arm from the early-return, so exam_residue returns 0 (clean) over an un-restored worktree
# mutant. Nothing else says a word — the history read still works, the clean half still passes, and
# --exam-mark-worktree still creates the state — but the state is invisible again. This is the seam
# 24EXAM-P5 was measured on: the g05-zero-registers residue that four separate channels reported clean.
#
# It must NOT red the clean half or the self-heal control: with er_worktree empty the dropped arm is inert.
#
# Verified against CODE: exam_residue's union early-return, exactly one occurrence.
set -eu

f=scripts/mutants.sh
before='  { [ -n "${er_hits}" ] || [ -n "${er_worktree:-}" ]; } || return 0'
n="$(grep -cF "${before}" "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g03t-worktree-half-is-dropped: expected exactly 1 union early-return in exam_residue," >&2
    echo "                               found ${n} in ${f}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$b=q{  { [ -n "${er_hits}" ] || [ -n "${er_worktree:-}" ]; } || return 0}; $a=q{  [ -n "${er_hits}" ] || return 0 # MUTANT g03t-worktree-half-is-dropped}} s/\Q$b\E/$a/' "${f}"

if grep -qF "${before}" "${f}"; then
    echo "g03t-worktree-half-is-dropped: the union early-return survived — mutation did not apply" >&2
    exit 1
fi
