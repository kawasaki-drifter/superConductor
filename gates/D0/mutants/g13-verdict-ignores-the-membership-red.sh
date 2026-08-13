#!/usr/bin/env sh
# MUTANT — G0.13: the verdict RUNS the membership backstop but IGNORES its verdict.
#
# The `|| { …; exit 1; }` that turns a red membership run into a failed round is replaced with `|| true`.
# The round still executes G0.10 at the verdict — so a reader skimming the recipe sees the call — but a red
# is swallowed and the GREEN echo prints anyway. This is `docs/04` A04's shape at the verdict: a check that
# runs and cannot fail. It re-opens 24TRIP-P18 while looking like the fix is present.
#
# WHICH GATE CATCHES IT. G0.13 requires the verdict call to couple failure to `exit 1`; with `|| true` in
# its place the call no longer gates GREEN, and G0.13 reds "calls the membership backstop but does not
# `exit 1` on its failure".
#
# FAITHFUL, NOT ADJACENT. The `bash scripts/tripwire-membership.sh` call itself survives — the mutation is
# precisely the removal of its teeth, not the removal of the call.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

old='bash scripts/tripwire-membership.sh >/dev/null 2>&1 || { echo "TRIPWIRE FAILED: the membership meta-gate G0.10 red — a declared tripwire has no observation this round (24TRIP-P18). The verdict cannot certify a round it did not fully observe. STOP."; exit 1; }'
new='bash scripts/tripwire-membership.sh >/dev/null 2>&1 || true'

if ! grep -qF -- "${old}" "${f}"; then
  echo "mutant g13-ignore-red: the verdict membership call was not found verbatim in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${old}" B="${new}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${old}" "${f}"; then
  echo "mutant g13-ignore-red: the exit-1 guard is STILL present — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- 'bash scripts/tripwire-membership.sh >/dev/null 2>&1 || true' "${f}"; then
  echo "mutant g13-ignore-red: the neutered call was not written — the mutation did not take" >&2
  exit 1
fi
echo "mutant applied: the verdict runs the membership meta-gate but swallows its red (24TRIP-P18 re-opened)"
