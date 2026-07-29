#!/usr/bin/env sh
# MUTANT — G-RET-a, second declared path: the sweep is the WHOLE directive, not its first entry.
#
# Every directive names TWO paths (core/bundlepath, gates/superd-resolve). The mutant above only proves
# the first is swept; a scanner that walked paths[0] and stopped would pass it, and the second path is
# where the claim actually lived first (change-log row 4 swept four prose strings out of g_sres_test.go).
# This mutant reinstates the scripts/run.sh override claim in that file — F-Q3-2 walking backwards.
#
# Real, not theatre: the file is a gate's prose, and a gate that justifies itself with a measured-false
# sentence teaches the next reader the invariant the project disproved. That is why row 4 exists.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/gates/superd-resolve/g_sres_test.go"

anchor='// ENV target is supervised and the bundled one stays cold. (This comment originally named scripts/run.sh'
claim='// ENV target is supervised and the bundled one stays cold. The target may equally come from an override (scripts/run.sh'

if ! grep -qF "${anchor}" "${f}"; then
  echo "mutant g-ret-a-second-path: anchor not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e "s#\Q${anchor}\E#${claim}#" "${f}"

if ! grep -qF 'an override (scripts/run.sh' "${f}"; then
  echo "mutant g-ret-a-second-path: the retracted claim is NOT in ${f} after the edit" >&2
  exit 1
fi
echo "mutant applied: gates/superd-resolve/g_sres_test.go re-asserts \"an override (scripts/run.sh\""
