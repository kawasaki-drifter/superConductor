#!/usr/bin/env sh
# MUTANT — G0.6, the evasion half: the parked entry prints its command on the INDEX line.
#
# Every entry in the real recipe puts its command on a separate indented line, so a scanner written to
# that layout would pass this gate while being defeated by one author who laid the entry out differently.
# That is the `gate/` (singular) defect: a path rule that protected `gates/` and was walked around by a
# directory one character away, in eleven minutes. The sibling mutant proves the common layout is caught;
# this one proves the check is about POSITION relative to the heading, not about line shape.
#
# Keep BOTH. Deleting this one leaves the formatting-evasion half unobserved, and formatting is the
# cheapest thing in the world to change.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

head_anchor='echo "== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt), NOT proven by this target =="'
parked="${head_anchor}
    echo \"  guard-wire-withholds-block -> guard-output/TestGGOWireB (LIVE)  go test -tags gate -count=1 -run TestGGOWireB_UnsafeOperatorFacingWithheld ./gates/guard-output/\""

if ! grep -qF -- "${head_anchor}" "${f}"; then
  echo "mutant g06-park-index-line: the unreachable heading not found in justfile — misread the recipe" >&2
  exit 1
fi

perl -0pi -e "s#\Q${head_anchor}\E#${parked}#" "${f}"

if ! grep -qF -- 'go test -tags gate -count=1 -run TestGGOWireB_UnsafeOperatorFacingWithheld ./gates/guard-output/' "${f}"; then
  echo "mutant g06-park-index-line: the parked entry was NOT inserted" >&2
  exit 1
fi
# The whole point of this mutant is the layout: the command must share a line with the index text, or it
# is the sibling mutant again and the evasion goes unobserved.
if ! grep -q 'guard-wire-withholds-block .* go test ' "${f}"; then
  echo "mutant g06-park-index-line: command is NOT on the index line — this is the sibling mutation" >&2
  exit 1
fi
head_line="$(grep -n 'unreachable-per-round (LIVE hardware' "${f}" | head -1 | cut -d: -f1)"
park_line="$(grep -n 'guard-wire-withholds-block ->' "${f}" | head -1 | cut -d: -f1)"
if [ "${park_line}" -le "${head_line}" ]; then
  echo "mutant g06-park-index-line: the entry landed ABOVE the heading — not parked" >&2
  exit 1
fi
echo "mutant applied: a deterministic tripwire is parked with its command on the index line"
