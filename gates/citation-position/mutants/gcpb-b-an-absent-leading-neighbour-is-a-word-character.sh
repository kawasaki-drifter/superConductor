#!/usr/bin/env sh
# MUTANT (G-CPB-b) — THE SHIPPED DEFECT, REPRODUCED. The leading neighbour is fetched BY INDEX with no
# guard, so at the first byte of a line the token is judged against a byte that is its own. CONTRACT.md
# §5 mutant 3 — the one mutant this unit was filed about.
#
# WHAT IT RESTORES, exactly: `before` is read unconditionally at one position to the left of the match.
# At column 1 that index is 0, and on this host that returns the FIRST BYTE OF THE LINE — which is the
# first byte of the token itself, always a digit, always a word character. The citation is discarded.
# It is not a hypothetical: it is what the census did in this tree until `24TRIP-P21` was fixed, and the
# fix is the guard this mutant removes.
#
# ITS DISCRIMINATION IS MEASURED AT ACCEPTANCE AND WRITTEN INTO THE REVIEW, NEVER PREDICTED. The
# contract expects it to red five arms; the number that goes in the record is the one that was run.
#
# NO ID-SHAPED TOKEN WITH NO LEDGER ROW IS WRITTEN AS A LITERAL IN THIS FILE — the census scans
# `gates/*/mutants/*.sh`, and a ghost id here would be a real violation. After this fix it would be one
# at column 1 as well, which is the whole subject of the unit.
#
# VERIFIED AGAINST CODE, NEVER COMMENTS: the guard must be there exactly once before the edit and gone
# after it, the boundary TEST itself must survive byte for byte (this mutant is about the guard, not the
# test — mutant 1 is the test), and the census must still run to its own END.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='        before = ""
        if (start > 1) before = substr(line, start - 1, 1)'
mutant='        before = substr(line, start - 1, 1)'

n="$(grep -cF -- '        if (start > 1) before = substr(line, start - 1, 1)' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
  echo "gcpb-b-an-absent-leading-neighbour-is-a-word-character: expected exactly one absent-neighbour" >&2
  echo "                                                       guard in ${f}; found ${n}. Re-author." >&2
  exit 1
fi

A="${anchor}" B="${mutant}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- 'if (start > 1) before' "${f}"; then
  echo "gcpb-b-an-absent-leading-neighbour-is-a-word-character: the guard survived — did not apply" >&2
  exit 1
fi
if ! grep -qF -- "${mutant}" "${f}"; then
  echo "gcpb-b-an-absent-leading-neighbour-is-a-word-character: the unguarded fetch is not in the file" >&2
  exit 1
fi
if ! grep -qF -- '        if (!wordchar(before) && !wordchar(substr(line, start + RLENGTH, 1))) {' "${f}"; then
  echo "gcpb-b-an-absent-leading-neighbour-is-a-word-character: the boundary test was altered too. This" >&2
  echo "                                                       mutant restores the shipped defect and must" >&2
  echo "                                                       leave the test itself standing." >&2
  exit 1
fi

probe="$(mktemp -d)"
out="$(sh "${f}" --check --root "${probe}" 2>&1 || true)"
rm -rf "${probe}"
case "${out}" in
*"CENSUS: CANNOT ANSWER"*) ;;
*)
  echo "gcpb-b-an-absent-leading-neighbour-is-a-word-character: the mutated census does not run to its" >&2
  echo "                                                       own END — it answered: ${out}" >&2
  exit 1
  ;;
esac
echo "mutant applied: an absent leading neighbour is fetched by index and judged as a word character"
