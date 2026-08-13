#!/usr/bin/env sh
# MUTANT — G0.14: the membership backstop goes back to TRUSTING `go test`'s EXIT CODE.
#
# This is OPEN-FINDINGS 24TRIP-P19 reproduced exactly. `scripts/tripwire-membership.sh` runs the membership
# meta-gate and then asks the one question the exit code cannot answer — DID IT RUN? — by counting the
# top-level pass event for the selected test. This mutant deletes that run-count guard, leaving the run and
# the `rc` check: the script still runs `go test`, still selects the membership meta-gate, still targets
# ./gates/D0/, and still fails when the meta-gate genuinely reds. What it no longer does is notice that
# `-run` matched NOTHING — `ok … [no tests to run]`, exit 0 — so an incomplete rename, a deletion, or a move
# behind another build tag makes the verdict certify a round in which membership was never checked.
#
# WHICH GATE CATCHES IT. G0.14 (TestG14_MembershipBackstopObservesTheRun) runs a temp-dir COPY of the script
# with the membership test name replaced by one that resolves to nothing and requires it to exit non-zero.
# With the guard gone that copy exits 0 and G0.14 reds. G0.13 stays GREEN under this mutation — it compares
# the script's text to its own constant and never asks whether a test of that name exists — which is why
# G0.14 exists at all.
#
# FAITHFUL, NOT ADJACENT. Only the guard block goes. The removal is exactly the "tidy the noisy check"
# edit a later author makes, and the resulting script is the r120 backstop's behaviour, byte-legible and
# fully callable.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/tripwire-membership.sh"

guard='if [ "${ran}" -lt 1 ]; then'

if ! grep -qF -- "${guard}" "${f}"; then
  echo "mutant g14-trusts-exit-code: the run-count guard was not found in ${f} — the mutant misread the script" >&2
  exit 1
fi

# Delete the whole `if [ "${ran}" -lt 1 ]; then … fi` block, and nothing else.
perl -0pi -e 's|if \[ "\$\{ran\}" -lt 1 \]; then\n.*?\nfi\n\n||s' "${f}"

if grep -qF -- "${guard}" "${f}"; then
  echo "mutant g14-trusts-exit-code: the run-count guard is STILL present — nothing was mutated" >&2
  exit 1
fi
# The mutation must leave the run itself intact, or it is a blunt gutting of the script rather than the
# defect: the backstop still has to run the membership meta-gate, just without noticing a no-match.
if ! grep -qF -- 'go test -json -tags gate -count=1 -run "${membership}" ./gates/D0/' "${f}"; then
  echo "mutant g14-trusts-exit-code: the go test invocation was lost — the mutation is not the defect" >&2
  exit 1
fi
if ! grep -qF -- 'if [ "${rc}" -ne 0 ]; then' "${f}"; then
  echo "mutant g14-trusts-exit-code: the exit-code check was lost — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: the membership backstop trusts go test's exit code again (24TRIP-P19 re-opened)"
