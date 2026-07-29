#!/usr/bin/env sh
# MUTANT — G-RET-b: a declared path that exists and sweeps nothing.
#
# The second property from OPEN-FINDINGS 24RET-P2: "a directive whose only surviving path is the declaring
# CONTRACT.md's own directory sweeps nothing but the declaration itself and should be unsweepable
# regardless." Existence is not the invariant — being SWEPT is. The declaring change log is excluded from
# its own sweep (it has to quote what it retracts), so a directive that names it resolves to exactly one
# file and then skips it: zero files read, clean sweep reported.
#
# Real, not theatre: the retraction is WRITTEN in that file, so naming it as the path to sweep is the
# obvious mistake to make — and it produces a directive that looks fully populated, points at a path that
# genuinely exists, and observes nothing. That is docs/04 #3 in one line of governance prose.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/gates/superd-resolve/CONTRACT.md"

anchor='RETRACTED "byte-identical to the command Anchors.swift composed" FROM core/bundlepath, gates/superd-resolve'
hollow='RETRACTED "byte-identical to the command Anchors.swift composed" FROM gates/superd-resolve/CONTRACT.md, gates/superd-resolve'

if ! grep -qF "${anchor}" "${f}"; then
  echo "mutant g-ret-b-hollow-path: directive not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e "s#\Q${anchor}\E#${hollow}#" "${f}"

if ! grep -qF 'FROM gates/superd-resolve/CONTRACT.md, gates/superd-resolve' "${f}"; then
  echo "mutant g-ret-b-hollow-path: the directive was NOT repointed in ${f}" >&2
  exit 1
fi
# The whole point is that the path EXISTS — if it did not, this would be the dead-path mutant and the
# "exists but sweeps nothing" property would go unobserved.
if [ ! -f "${f}" ]; then
  echo "mutant g-ret-b-hollow-path: the declared path does not exist — wrong mutation" >&2
  exit 1
fi
echo "mutant applied: one directive declares its own change log as the path to sweep"
