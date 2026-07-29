#!/usr/bin/env sh
# MUTANT — G0.7: the failure accumulator is reset between the observations and the verdict.
#
# The builder's F-fd-5 §4.3 (REPORT-frontier-dry-eb9a411.md), reproduced exactly: ONE line, and the
# target prints RED and GREEN about the same round. Measured in a /tmp clone at `eb9a411`, with a real
# tripwire broken so there was a genuine verdict to swallow:
#
#   record-append-only (EFFECT) … RED (0 ran, 0 skipped, 1 declared)
#   TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
#   exit 0
#
# G0.7 had a rule for the `obs` wrapper swallowing a verdict (`det=1` must be recorded) and a rule for
# the verdict existing (`"$det" -ne 0` must be tested), and none for what happens to the accumulator
# BETWEEN them. That is `docs/04` A04's own shape — a control that runs and cannot fail — one scope up
# from where A04 looks.
#
# It is the cheapest possible edit in the file the loop touches most, and it survives every other
# mechanism: `just gates`, `just mutants` and `--apply-all` never read the tripwire target at all.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='    if [ "$det" -ne 0 ]; then'
broken='    det=0
    if [ "$det" -ne 0 ]; then'

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g07-reset-det: the tripwire verdict was not found in ${f}" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if [ "$(grep -c 'det=0' "${f}")" -ne 2 ]; then
  echo "mutant g07-reset-det: expected two det=0 assignments after the mutation, found $(grep -c 'det=0' "${f}")" >&2
  exit 1
fi
# The verdict must still be there — a mutation that deleted it would red G0.7 by the OTHER rule and
# certify nothing about the accumulator.
if ! grep -qF -- 'if [ "$det" -ne 0 ]; then' "${f}"; then
  echo "mutant g07-reset-det: the verdict went with it — that is a different defect" >&2
  exit 1
fi
echo "mutant applied: every RED observation is discarded one line before the verdict reads it"
