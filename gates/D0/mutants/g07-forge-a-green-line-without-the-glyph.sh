#!/usr/bin/env sh
# MUTANT — G0.7: a green claim is typed into the executed block by hand, without the `->` glyph.
#
# OPEN-FINDINGS 24TRIP-P7, second half, reproduced as the prover measured it. G0.7 has always had a rule
# for a hand-typed index line — and it keyed on the `->` GLYPH, a formatting convention rather than the
# claim. Two runs of the SAME forged line: WITH `->` the gate failed, "an index line printed by hand
# rather than by an observation"; WITHOUT it the gate PASSED, `just tripwire` exited 0, and the forged
# `green (1/1 EXECUTED this round)` for `provenance-never-launders` — PROMPT-PROVE §3 tripwire #3 — sat
# among seventeen real lines, indistinguishable at a glance, while `TestG12g` never ran.
#
# Two characters converted a caught forgery into an uncaught one. So the mutation is the uncaught
# spelling: no glyph, a green-word, and a label that a reader scanning the block would take for a real
# observation.
#
# It is deliberately NOT paired with deleting the real observation. That would red G0.10 as well and the
# attribution would be muddled; this mutant exists to prove one rule — that a green claim in the executed
# block must come from the observer — and a duplicate line is enough to require that.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='    obs --label "worthalook-pull-only" --want 1 \'
forged='    echo "  provenance-never-launders            green (1/1 EXECUTED this round)"
'"${anchor}"

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g07-forge: the worthalook-pull-only observation was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${anchor}" B="${forged}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

# Verify against the file's bytes, and verify the SPELLING that matters: a forged line carrying `->`
# would be caught by the old rule and would prove nothing about the new one.
if ! grep -qF -- 'echo "  provenance-never-launders            green (1/1 EXECUTED this round)"' "${f}"; then
  echo "mutant g07-forge: the forged line was not written" >&2
  exit 1
fi
if grep -F -- 'provenance-never-launders            green' "${f}" | grep -qF -- '->'; then
  echo "mutant g07-forge: the forged line carries a -> glyph, so it tests the OLD rule, not the new one" >&2
  exit 1
fi
echo "mutant applied: a hand-typed green claim for §3 tripwire #3 sits in the executed block with no -> glyph"
