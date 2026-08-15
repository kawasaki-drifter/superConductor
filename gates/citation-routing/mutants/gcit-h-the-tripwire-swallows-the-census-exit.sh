#!/usr/bin/env sh
# MUTANT (G-CIT-h) — the tripwire runs the census, PRINTS its failure, and carries on to certify the round
# anyway. CONTRACT.md §5 mutant 6, the swallowed-exit half.
#
# THE MUTATION IS ONE LINE: the `exit 1` at the end of the abort block. Everything a reader would look for
# survives — the census still runs FIRST, its violation lines still print at the top of the transcript, the
# whole "TRIPWIRE FAILED: the citation census ..." paragraph with its three remedies still prints. Only the
# verdict stops depending on it. A `just tripwire` transcript under this mutation opens with the failure and
# ends with `TRIPWIRE: deterministic subset GREEN`, exit 0, and the round is certified.
#
# THIS IS THE PROJECT'S OWN MEASURED FAILURE, IN THIS EXACT TARGET. `24TRIP-P6`: an index line printed while
# the observation behind it had been silently retired, because the target judged sections by an exit code
# that could not carry a failure — and main once sat parked on a temp-mutant of THIS justfile that made
# `just tripwire` unable to carry a failure while printing "deterministic subset GREEN". A census whose
# result the verdict does not read is `prover-pass73` (perfecting a message nobody delivers) and `24TRIP-P6`
# (a second index nobody consults) at once, and it is the reason a seam is an ARM of this unit rather than a
# line in its report.
#
# WHY IT MUST BE A SEPARATE MUTANT FROM THE RELOCATION ONE. This half reds G-CIT-h's FIRST clause (the
# tripwire exited 0). The sibling `gcit-h-the-census-runs-after-the-verdict` reds its THIRD (the verdict
# printed GREEN and then failed). Neither reaches the other's clause, and an arm whose clauses are certified
# by nothing is an arm that can be weakened by anyone.
#
# FAIL-SAFE DIRECTION, STATED: if `just tripwire` were red for an unrelated reason, this mutant would fail
# to red (the arm would see a non-zero exit and pass), never red falsely. A wrong answer here is a missing
# certification, not a fabricated one.
#
# VERIFIED AGAINST CODE: the anchor is the abort's own last two lines, matched with their punctuation
# INCLUDING the justfile's literal backslash-escaped backticks; the post-condition asserts no `exit 1`
# follows the abort's final echo, and that the census invocation and the abort's detection are untouched.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='      echo "Re-run it alone with \`just citations\`. STOP."
      exit 1'
replacement='      echo "Re-run it alone with \`just citations\`. STOP."'

n_anchor="$(grep -cF -- 'echo "Re-run it alone with \`just citations\`. STOP."' "${f}" || true)"
if [ "${n_anchor}" -ne 1 ]; then
  echo "gcit-h-the-tripwire-swallows-the-census-exit: expected exactly one census abort in ${f}; found" >&2
  echo "                                             ${n_anchor}. The tripwire recipe has been reshaped —" >&2
  echo "                                             re-author this mutant." >&2
  exit 1
fi

A="${anchor}" B="${replacement}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -A1 -F -- 'echo "Re-run it alone with \`just citations\`. STOP."' "${f}" | grep -qF -- 'exit 1'; then
  echo "gcit-h-the-tripwire-swallows-the-census-exit: the abort survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- 'if [ "$cit" -ne 0 ]; then' "${f}"; then
  echo "gcit-h-the-tripwire-swallows-the-census-exit: the census DETECTION was removed too. This mutant must" >&2
  echo "                                             leave it standing — the point is that the tripwire sees" >&2
  echo "                                             the failure, prints it, and certifies anyway." >&2
  exit 1
fi
if ! grep -qF -- '      sh scripts/citations.sh --check --root "${SC_CITATIONS_ROOT}"' "${f}"; then
  echo "gcit-h-the-tripwire-swallows-the-census-exit: the census invocation was altered too — the arm would" >&2
  echo "                                             then red because the census never ran." >&2
  exit 1
fi
if ! grep -qF -- 'echo "TRIPWIRE: deterministic subset GREEN' "${f}"; then
  echo "gcit-h-the-tripwire-swallows-the-census-exit: the verdict line was altered too — same reason." >&2
  exit 1
fi
echo "mutant applied: the tripwire prints the census failure and certifies the round anyway"
