#!/usr/bin/env sh
# MUTANT (G-CPB-f) — the census SEES a citation at the first byte of a line when reporting violations and
# does not COUNT it towards its own anti-vacuity floor. CONTRACT.md §5 mutant 7.
#
# THIS IS THE SHAPE OF A FIX THAT LANDS IN THE REPORTER AND NOT IN THE EXTRACTOR, and it is the reason
# the shipped fix is where it is. Everything an ordinary reader looks at goes on working: violations are
# reported at the right lines, the declaration window still covers, exit codes are right on any tree that
# clears the floor by other means. What breaks is the mechanism that decides whether the census is
# entitled to speak at all — a fully routed tree whose citations all begin their lines answers CANNOT
# ANSWER, i.e. silence with a reason attached, and the opposite error is the live one: the floor is a
# guard against reporting success over an empty input set, and a floor that cannot see a whole position
# is a guard that can be walked past.
#
# IT IS INVISIBLE TO EVERY ARM BUT THE FLOOR ARM AND THE INVARIANCE ARM, which is exactly why the floor
# arm exists. The contract predicts `G-CPB-b` stays GREEN under it; that prediction is MEASURED at
# acceptance and written into the review, never asserted here.
#
# NO ID-SHAPED TOKEN WITH NO LEDGER ROW IS WRITTEN AS A LITERAL IN THIS FILE — the census scans
# `gates/*/mutants/*.sh`. The ids named in prose all have rows.
#
# VERIFIED AGAINST CODE, NEVER COMMENTS: exactly one place records a cited id before the edit; after it
# that record is position-conditioned while the RECOGNISER, the boundary test and the per-site window are
# all untouched — the reporting path must keep working, or this mutant is just mutant 3 again.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='            cited[id] = 1'
mutant='            if (index(L[i], id) != 1) cited[id] = 1'

n="$(grep -cF -- "${anchor}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
  echo "gcpb-f-the-floor-counts-only-mid-line-citations: expected exactly one place recording a cited id" >&2
  echo "                                                in ${f}; found ${n}. Re-author." >&2
  exit 1
fi

A="${anchor}" B="${mutant}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qxF -- "${anchor}" "${f}"; then
  echo "gcpb-f-the-floor-counts-only-mid-line-citations: the record survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- "${mutant}" "${f}"; then
  echo "gcpb-f-the-floor-counts-only-mid-line-citations: the mutated record is not in the file" >&2
  exit 1
fi
if ! grep -qF -- '        if (start > 1) before = substr(line, start - 1, 1)' "${f}"; then
  echo "gcpb-f-the-floor-counts-only-mid-line-citations: the recogniser was altered too. The reporting" >&2
  echo "                                                path must keep seeing column 1, or this is not the" >&2
  echo "                                                reporter/extractor split it exists to catch." >&2
  exit 1
fi
if ! grep -qF -- '            if (((i in D) && D[i] == id) || (((i - 1) in D) && D[i - 1] == id)) continue' "${f}"; then
  echo "gcpb-f-the-floor-counts-only-mid-line-citations: the per-site window was altered too — same reason." >&2
  exit 1
fi

probe="$(mktemp -d)"
out="$(sh "${f}" --check --root "${probe}" 2>&1 || true)"
rm -rf "${probe}"
case "${out}" in
*"CENSUS: CANNOT ANSWER"*) ;;
*)
  echo "gcpb-f-the-floor-counts-only-mid-line-citations: the mutated census does not run to its own END —" >&2
  echo "                                                it answered: ${out}" >&2
  exit 1
  ;;
esac
echo "mutant applied: the cited-id floor counts only citations that do not begin their line"
