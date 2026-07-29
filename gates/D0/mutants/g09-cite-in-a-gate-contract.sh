#!/usr/bin/env sh
# MUTANT — G0.9, the scope half: the dangling citation is in a gate's CONTRACT.md.
#
# Keep BOTH. The sibling proves the walk reaches `scripts/`; this proves it reaches `gates/*/CONTRACT.md`,
# which is where `24MUT-P3` is actually cited (gates/guard-output/CONTRACT.md) and is the file class
# `docs/06` §3 makes load-bearing for reopening a frozen gate. A walk that covered scripts and stopped at
# the gate tree would pass its sibling and miss the real instance — the shape of the path rule that
# protected `gates/` and was walked around by a directory named `gate/`.
#
# `gates/superd/` is deliberately NOT this unit's own gate directory: the runner refuses a mutation of
# the unit under certification, and correctly.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/gates/superd/CONTRACT.md"

ghost="24GHO"'ST-P8'

if [ ! -f "${f}" ]; then
  echo "mutant g09-contract-citation: ${f} does not exist — the mutant misread the tree" >&2
  exit 1
fi
if grep -qF -- "${ghost}" "${root}/OPEN-FINDINGS.md"; then
  echo "mutant g09-contract-citation: the synthetic id HAS a row — it would route, and nothing is wrong" >&2
  exit 1
fi

printf '\n<!-- reopened under %s; see the change log. -->\n' "${ghost}" >> "${f}"

if ! grep -qF -- "reopened under ${ghost}" "${f}"; then
  echo "mutant g09-contract-citation: the citation was NOT appended" >&2
  exit 1
fi
echo "mutant applied: a gate CONTRACT.md cites a finding id that has no row in OPEN-FINDINGS.md"
