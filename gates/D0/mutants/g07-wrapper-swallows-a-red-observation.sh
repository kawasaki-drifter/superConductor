#!/usr/bin/env sh
# MUTANT — G0.7: the `obs` wrapper stops recording a RED observation.
#
# The observer can be perfect and the round still blind if nothing reads its verdict. `obs` is one line
# and the whole binding between "this observation went red" and "this target fails"; drop it and every
# index line still prints its own honest RED while `just tripwire` exits 0 and says GREEN. That is
# 24TRIP-P2's shape — the verdict is produced and never looked at — one layer above where it was found.
#
# `det=0` rather than deleting the suffix: a fake control that LOOKS like error handling is the version
# that survives review (docs/04 #2, and gates/antipattern A04's whole reason for existing).
# The anchors go through the ENVIRONMENT, not through shell interpolation into the perl program. That is
# not tidiness: `perl -0pi -e "s#\Q${anchor}\E#..."` lets PERL interpolate `${ran}`, `${want}` and `$@`
# out of the anchor before it ever becomes a pattern, so the match silently fails and the mutant reports
# FAILED TO APPLY. Measured on this file's first run. Same lesson as g-go-wire-b one round ago.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }'
broken='obs() { bash scripts/tripwire-observe.sh "$@" || det=0; }'

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g07-swallow: the obs wrapper was not found in the justfile — the mutant misread the recipe" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g07-swallow: the wrapper is unchanged — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g07-swallow: the swallowing wrapper was not written" >&2
  exit 1
fi
echo "mutant applied: the tripwire wrapper discards a RED observation"
