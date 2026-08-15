#!/usr/bin/env sh
# MUTANT — G0.15: a live product warrant is credited to a unit that is certified by nothing.
#
# OPEN-FINDINGS `24GROUND-P18` REPRODUCED IN THE FILE IT HAPPENED IN, by the act that actually produced it.
# The finding was never a typo: the epithet propagated by COPY across three rounds — one contract, then two
# product comments, then a second contract — each author reasonably trusting the last, and the tree could
# have answered the question at any of them. So this mutant does not invent a sentence; it takes one of the
# THREE TRUE warrants the builder landed at `2c6da6f7` and moves it onto the wrong unit. One path token
# changes. The decision, the epithet, the arm id, the row id and the surrounding argument are untouched, so
# every text-shaped check of this comment still passes and the sentence still reads exactly like a warrant.
#
# THE SUBJECT UNIT IS RE-MEASURED HERE, NOT ASSUMED: the script refuses to run if the unit it credits has
# acquired a recorded mutant since this was written, because then the planted claim would be TRUE and the
# mutant would be certifying nothing (docs/04 #3 — the mutant that mutates nothing and reports success).
#
# EVERY CLAIM-SHAPED TOKEN IN THIS FILE IS ASSEMBLED AT RUN TIME. G0.15 scans `gates/**/*.sh`, so a literal
# `<unit>`-plus-epithet written here would be a REAL claim in the standing corpus: the true one would make
# this script hostage to another unit's certification, and the false one would red the gate merely by
# existing — a mutant that reds by being on disk certifies nothing about the code. `g09`'s two mutants
# assemble their finding ids for exactly this reason and record that the gate caught their first literal.
#
# WHICH GATE CATCHES IT. G0.15 (TestG015_ACertificationClaimResolves) resolves every certification claim in
# the standing corpus against the tree and reds with the claim quoted. Nothing else in the tree can: `G0.9`
# resolves finding IDs, `G0.10`/`G0.11` resolve tripwire index lines, `go build` and `gofmt` are blind to
# the contents of a comment, and the arc's own gates (`G-FRC`/`G-FPS`/`G-FPP`) stay GREEN under this — the
# veto's behaviour does not move one bit, which is precisely why this defect survived five landings.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/api/grounding/support.go"

# Assembled: see the header. `unit_ok` has recorded mutants; `unit_bad` has none and never has.
unit_ok="gates/"'grounding-frame-class'
unit_bad="gates/"'grounding-support-per-clause'
kept_a="gates/"'grounding-frame-position'
kept_b="gates/"'grounding-frame-punctuation'

anchor="// \`${unit_ok}\`'s accepted, mutant-certified \`G-FRC-e\` (\`e2\`),"
mutated="// \`${unit_bad}\`'s accepted, mutant-certified \`G-FRC-e\` (\`e2\`),"

if [ ! -f "${f}" ]; then
  echo "mutant g15-copied-warrant: ${f} does not exist — the mutant misread the tree" >&2
  exit 1
fi
if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g15-copied-warrant: the warrant line was not found in ${f} — the mutant misread the source" >&2
  exit 1
fi
if grep -qF -- "${mutated}" "${f}"; then
  echo "mutant g15-copied-warrant: the false warrant is ALREADY in the file — nothing to plant" >&2
  exit 1
fi

# The planted claim must be FALSE, or this mutant certifies nothing. Re-measured, never assumed: a unit is
# certified iff it holds a `mutants/<x>.sh` with its `<x>.gate` — the pair `--verify-coverage` counts.
for msh in "${root}/${unit_bad}/mutants/"*.sh; do
  [ -f "${msh}" ] || continue
  if [ -f "${msh%.sh}.gate" ]; then
    echo "mutant g15-copied-warrant: ${unit_bad} now HAS a recorded mutant — the planted claim would be" >&2
    echo "         TRUE and the mutation would certify nothing. Re-point this mutant." >&2
    exit 1
  fi
done
# And the unit must still BE a unit by the coverage target's definition, or G0.15 skips the claim as a
# path it does not recognise and the mutation is invisible rather than caught.
if ! ls "${root}/${unit_bad}"/g*_*.go >/dev/null 2>&1; then
  echo "mutant g15-copied-warrant: ${unit_bad} no longer holds a gate file — G0.15 would not resolve the" >&2
  echo "         claim at all. Re-point this mutant." >&2
  exit 1
fi

A="${anchor}" B="${mutated}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g15-copied-warrant: the true warrant is STILL present — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${mutated}" "${f}"; then
  echo "mutant g15-copied-warrant: the false warrant was not written — the mutation did not take" >&2
  exit 1
fi
# FAITHFUL, NOT ADJACENT: exactly one path token moved. The other two units of the same warrant, and the
# decision the paragraph documents, must survive — a mutation that gutted the comment would red G0.15 by
# emptying the corpus rather than by lying to it, and the anti-vacuity floors would be doing the work.
for kept in "${kept_a}" "${kept_b}"; do
  if ! grep -qF -- "${kept}" "${f}"; then
    echo "mutant g15-copied-warrant: ${kept} was lost from the comment — the mutation is not the defect" >&2
    exit 1
  fi
done
if ! grep -qF -- 'var frameOperators = map[string]bool{' "${f}"; then
  echo "mutant g15-copied-warrant: the table the comment governs was lost — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: a live product warrant is credited to a unit with no recorded mutant (24GROUND-P18 re-opened)"
