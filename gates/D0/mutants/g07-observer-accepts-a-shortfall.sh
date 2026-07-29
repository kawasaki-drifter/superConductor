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
#
# REWRITTEN 2026-07-29 for the observer's new shape (24TRIP-P8): the comparison is no longer
# `ran -ne want` but `selected -ne want`, where `selected` is `ran + skipped` — because unreachability is
# a statement about EXECUTION and the count is a statement about MEMBERSHIP, and evaluating them in one
# expression was the defect. The mutation is the same defect; only the anchor moved. This mutant ROTTED
# silently when the observer changed and `--apply-all` reported FAILED TO APPLY rather than a false
# certification — which is the runner working, and is why a rewritten observer must be followed by a full
# pass and not by reading. Recorded in REVIEW-24TRIP-P7-P8-P9.md §4.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/tripwire-observe.sh"

anchor='if [ "${selected}" -ne "${want}" ]; then'
broken='if [ "${selected}" -lt 0 ]; then'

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
