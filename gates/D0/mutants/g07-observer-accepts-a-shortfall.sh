#!/usr/bin/env sh
# MUTANT — G0.7: the observer stops comparing what RAN against what was declared.
#
# This is OPEN-FINDINGS 24TRIP-P6 put back, at its root. Before the observer existed, `just tripwire`
# judged each tripwire by `go test`'s exit code, and `go test -run` matching nothing exits 0 — so a
# renamed, deleted or retagged tripwire printed its index line, its teeth and `deterministic subset
# GREEN`. The count comparison is the entire repair; neuter it and the target is back where it was, with
# the added insult that it now prints a specific number of tests it did not observe.
#
# The mutation keeps the branch, the message and the exit path intact and makes the PREDICATE never
# fire — the shape of docs/04 #2 (a constant predicate), and the honest reproduction of "someone
# rewrites this condition and gets it wrong". A defect that deletes the whole block would also be caught
# by a gate that merely greps for the word "want".
# The anchors go through the ENVIRONMENT, not through shell interpolation into the perl program. That is
# not tidiness: `perl -0pi -e "s#\Q${anchor}\E#..."` lets PERL interpolate `${ran}`, `${want}` and `$@`
# out of the anchor before it ever becomes a pattern, so the match silently fails and the mutant reports
# FAILED TO APPLY. Measured on this file's first run. Same lesson as g-go-wire-b one round ago.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/tripwire-observe.sh"

anchor='if [ "${ran}" -ne "${want}" ]; then'
broken='if [ "${ran}" -lt 0 ]; then'

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g07-shortfall: the count comparison was not found in ${f} — the mutant misread the observer" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

# Verify against the file's bytes, not against the mutation's own confidence.
if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g07-shortfall: the comparison is still there — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g07-shortfall: the neutered comparison was not written" >&2
  exit 1
fi
echo "mutant applied: the tripwire observer no longer notices that fewer tests ran than were declared"
