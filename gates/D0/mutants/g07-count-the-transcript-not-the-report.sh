#!/usr/bin/env sh
# MUTANT — G0.7: the observer counts the tests' TRANSCRIPT again instead of their structured report.
#
# OPEN-FINDINGS 24TRIP-P9, put back: `ran` was `grep -c '^--- PASS'` over the output of the very tests it
# was counting. That measures text in a stream, not tests that ran — a proxy for the effect, which is the
# class this role exists for, sitting inside the mechanism built to enforce it. MEASURED: a one-test
# package writing two `--- PASS: …` lines to stdout at column 0 satisfied `--want 3` and printed
# `green (3/3 EXECUTED this round)`.
#
# It was a hazard rather than a live defect at the time, and it is worth a mutant because of what this
# tree does routinely: gate tests capture and echo `go test -v` transcripts (G0.6's `runsGreenHere`,
# G0.7's own `runObserver`, `gates/L1.3`'s livegates printing `just run` output). The day a §3 tripwire's
# gate prints one on its SUCCESS path, its declaration silently covers a member that was removed — and
# `record-tamper-EVIDENT (DDL)` (`--want 5`) is exactly the family where that matters.
#
# THIS MUTATION REVERTS THE CHANNEL, NOT ONE LINE, and that is faithful: the fix for 24TRIP-P9 and for
# 24TRIP-P8's anchoring asymmetry was the same change — read `go test -json` events instead of the text
# stream — so putting the text stream back restores both. Recorded in REVIEW-24TRIP-P7-P8-P9.md §4 rather
# than papered over, because a mutant whose blast radius is wider than its name is a mutant that gets
# misread at 3am. The gate reds at the first control it breaks; the failing LINE names which.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/tripwire-observe.sh"

run_anchor='  output="$(go test -json -tags "${tags}" -count=1 -run "${run}" "${pkg}" 2>&1)"; rc=$?'
run_broken='  output="$(go test -tags "${tags}" -count=1 -v -run "${run}" "${pkg}" 2>&1)"; rc=$?'

ran_anchor='ran="$(printf '"'"'%s\n'"'"' "${output}" | grep -cE '"'"'"Action":"pass",[^}]*"Test":"[^"/]+"'"'"')"'
ran_broken='ran="$(printf '"'"'%s\n'"'"' "${output}" | grep -c '"'"'^--- PASS'"'"')"'

skip_anchor='skipped="$(printf '"'"'%s\n'"'"' "${output}" | grep -cE '"'"'"Action":"skip",[^}]*"Test":"[^"/]+"'"'"')"'
skip_broken='skipped="$(printf '"'"'%s\n'"'"' "${output}" | grep -c -- '"'"'--- SKIP'"'"')"'

for a in "${run_anchor}" "${ran_anchor}" "${skip_anchor}"; do
  if ! grep -qF -- "${a}" "${f}"; then
    echo "mutant g07-transcript: an anchor was not found in ${f} — the mutant misread the observer" >&2
    exit 1
  fi
done

A="${run_anchor}"  B="${run_broken}"  perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"
A="${ran_anchor}"  B="${ran_broken}"  perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"
A="${skip_anchor}" B="${skip_broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

# Verify all three landed, against the file's bytes. A partial application would leave JSON events being
# counted by a text grep — every count zero, every line red, and a RED for a reason that is not the
# defect. RED is not the bar; RED for the right reason is.
#
# Each check is against the WHOLE anchor line, never against a fragment. The first draft of this mutant
# asked whether the string `go test -json` appeared anywhere in the file and refused to apply, because
# the observer's header COMMENT explains why it reads JSON — a self-check that cannot tell a mention from
# a use, which is the same shape as A04 flagging the comment that explains A04 and as G0.6's first draft
# opening its scan at a comment quoting its own heading. Caught by --apply-all, not by reading.
for a in "${run_anchor}" "${ran_anchor}" "${skip_anchor}"; do
  if grep -qF -- "${a}" "${f}"; then
    echo "mutant g07-transcript: an anchor line survived the revert — the mutation is partial, and a partial revert reds for the wrong reason" >&2
    exit 1
  fi
done
if ! grep -qF -- "${ran_broken}" "${f}"; then
  echo "mutant g07-transcript: the transcript counter was not written" >&2
  exit 1
fi
echo "mutant applied: the observer counts --- PASS lines in the transcript of the tests it is counting"
