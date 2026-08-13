#!/usr/bin/env sh
# MUTANT — G0.14: the run count is taken from the PACKAGE's pass event, not the TEST's.
#
# The counter's pattern loses its `"Test":"<membership>"` clause, so it matches
# `{"Action":"pass","Package":"superconductor/gates/D0","Elapsed":…}` — the event `go test -json` emits for
# a package that ran NO tests at all. `ran` is then 1 on a `-run` that matched nothing, the guard passes,
# and the backstop certifies vacuously with a run-count check visibly present in the file.
#
# This is the proxy defect in its purest form, and it is not hypothetical: `scripts/tripwire-observe.sh`
# carries a comment about the same trap (a package-level `pass` event carrying no `Test` field would satisfy
# a declaration on its own), and its counting patterns are narrow for exactly this reason. A later author
# "simplifying" the quoting of this grep would produce this line.
#
# WHICH GATE CATCHES IT. G0.14's probe copy selects a name that resolves to nothing; the package still
# passes, the loosened pattern counts 1, the copy exits 0 and G0.14 reds. Every text-scanning check stays
# green: the script still runs the meta-gate, still names it, still counts something.
#
# FAITHFUL, NOT ADJACENT. Only the pattern's test clause goes; the `grep -cE`, the guard, the run and the
# refusal text are untouched.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/tripwire-membership.sh"

old='grep -cE '"'"'"Action":"pass",[^}]*"Test":"'"'"'"${membership}"'"'"'"'"'"')"'
new='grep -cE '"'"'"Action":"pass"'"'"')"'

if ! grep -qF -- "${old}" "${f}"; then
  echo "mutant g14-package-event: the counter pattern was not found in ${f} — the mutant misread the script" >&2
  exit 1
fi

A="${old}" B="${new}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${old}" "${f}"; then
  echo "mutant g14-package-event: the narrow pattern is STILL present — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- 'ran="$(printf ' "${f}"; then
  echo "mutant g14-package-event: the counter assignment was lost — the mutation is not the defect" >&2
  exit 1
fi
if ! grep -qF -- 'if [ "${ran}" -lt 1 ]; then' "${f}"; then
  echo "mutant g14-package-event: the run-count guard was lost — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: the backstop counts the package's pass event, not the meta-gate's (24TRIP-P19 re-opened)"
