#!/usr/bin/env sh
# MUTANT (G0.3q2) — the start guard defers to the branch NAME, so it never fires.
#
# drive.sh already had the right instinct one guard up — "HEAD left main; something happened that
# nobody understands yet" — and asked one level too coarse: A MUTANT COMMIT ON MAIN IS STILL ON MAIN.
# This mutation subordinates the new commit-level question to the old name-level one, so the residue
# check can only fire in the state where the branch guard has already stopped the loop. It is dead
# code that reads as a control.
#
# MEASURED at 7d3c9544, before the guard existed: the loop starts on a temp-mutant HEAD, the round
# runs, and the builder's honest work lands ON TOP of a mutation authored to make a gate red, under
# an honest message, with the reflog the only place the truth survives. That happened in this
# repository on 2026-07-31 and the burying commit is cf0d1d0a -> 9591c320.
#
# A REAL BUG SOMEONE COULD SHIP: guarding a new check behind the existing one is how a nervous hand
# adds a control it does not fully trust — and it is indistinguishable from the real thing on every
# ordinary round, because on every ordinary round both guards are silent.
#
# It must NOT red the `ordinary-head` arm: the loop still runs a normal round. That half is
# load-bearing here — this guard's PREDECESSOR at drive.sh:135-139 fired on round 1, falsely,
# unconditionally, and a fix that refuses every HEAD would be that defect again.
#
# Verified against CODE: the residue guard's condition, exactly one occurrence.
set -eu

before='  if [ "$residue_rc" -eq 1 ]; then'
n="$(grep -cF "${before}" drive.sh)"
if [ "${n}" -ne 1 ]; then
    echo "g03q2-branch-name-only: expected exactly 1 residue guard condition in drive.sh," >&2
    echo "                        found ${n}. Re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's{  if \[ "\$residue_rc" -eq 1 \]; then}{  if [ "\$residue_rc" -eq 1 ] && [ "\$branch" != "main" ]; then # MUTANT g03q2-branch-name-only}' drive.sh

if grep -qF "${before}" drive.sh; then
    echo "g03q2-branch-name-only: the residue guard condition survived — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF '# MUTANT g03q2-branch-name-only' drive.sh; then
    echo "g03q2-branch-name-only: the branch-name subordination is not present — mutation did not apply" >&2
    exit 1
fi
if ! bash -n drive.sh 2>/dev/null; then
    echo "g03q2-branch-name-only: the mutated driver is not valid shell" >&2
    exit 1
fi
exit 0
