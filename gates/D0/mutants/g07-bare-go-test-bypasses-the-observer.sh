#!/usr/bin/env sh
# MUTANT — G0.7, the bypass half: a tripwire is added to the executed block the OLD way.
#
# Not a hypothetical. It is how every line in that block was written until 24TRIP-P6, and it is what the
# next author will reach for, because a bare `go test -run ...` is shorter than an observation and looks
# identical in the output. The line runs, it exits 0 whether or not it matched anything, nothing counts
# it, and the target still prints GREEN — which is the whole finding.
#
# The mutation is deliberately a PLAUSIBLE addition rather than a corruption of an existing line: the
# defect this gate exists for arrives as new work, not as vandalism.
# The anchors go through the ENVIRONMENT, not through shell interpolation into the perl program. That is
# not tidiness: `perl -0pi -e "s#\Q${anchor}\E#..."` lets PERL interpolate `${ran}`, `${want}` and `$@`
# out of the anchor before it ever becomes a pattern, so the match silently fails and the mutant reports
# FAILED TO APPLY. Measured on this file's first run. Same lesson as g-go-wire-b one round ago.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='    obs() { bash scripts/tripwire-observe.sh "$@" || det=1; }'
added="${anchor}
    go test -tags gate -count=1 -run 'TestG22a_RecordIsAppendOnly' ./gates/L2.2/
    det2=\$?
    [ \"\$det2\" -ne 0 ] && det=\$det2"

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g07-bypass: the obs wrapper was not found in the justfile — the mutant misread the recipe" >&2
  exit 1
fi

A="${anchor}" B="${added}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if ! grep -qF -- "go test -tags gate -count=1 -run 'TestG22a_RecordIsAppendOnly' ./gates/L2.2/" "${f}"; then
  echo "mutant g07-bypass: the bare go test was NOT inserted" >&2
  exit 1
fi
# It must land ABOVE the parked heading, or it is not in the executed block and there is no defect.
head_line="$(grep -n 'unreachable-per-round (LIVE hardware' "${f}" | head -1 | cut -d: -f1)"
add_line="$(grep -n "go test -tags gate -count=1 -run 'TestG22a_RecordIsAppendOnly'" "${f}" | head -1 | cut -d: -f1)"
if [ "${add_line}" -ge "${head_line}" ]; then
  echo "mutant g07-bypass: the bare go test landed BELOW the parked heading (${add_line} >= ${head_line}) — that is G0.6's block, not G0.7's" >&2
  exit 1
fi
echo "mutant applied: an uncounted bare go test runs a tripwire in the executed block"
