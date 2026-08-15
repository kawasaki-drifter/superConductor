#!/usr/bin/env sh
# MUTANT (G-CPB-c) — the LEADING boundary check is deleted: an id-shaped token is a citation whatever
# byte sits before it. CONTRACT.md §5 mutant 1.
#
# THIS IS THE CHEAPEST GREEN AVAILABLE FOR THIS UNIT, AND THAT IS WHY IT IS OWED. The property is
# "an absent leading neighbour is not a word character". The one-character way to buy it is to stop
# asking about the leading neighbour at all — and the finding measured that the whole accepted sibling
# gate stays `ok` with exactly this deleted. It is a defect someone ships: every version string, every
# date, every id welded into a longer word becomes a citation, and the census then reds honest trees.
#
# NO ID-SHAPED TOKEN WITH NO LEDGER ROW IS WRITTEN AS A LITERAL IN THIS FILE — the census scans
# `gates/*/mutants/*.sh`, so a ghost id here would be a REAL violation in the standing corpus, and after
# `24TRIP-P21` it would be one at column 1 too. The ids named in prose all have rows.
#
# VERIFIED AGAINST CODE, NEVER COMMENTS. The pre-condition counts the anchor and refuses on anything but
# exactly one. The post-conditions assert the leading test is GONE, the TRAILING test SURVIVES (or a RED
# could be the trailing half failing instead), and that the census still parses and reaches its own END —
# a mutation that merely breaks the program reds every arm for a reason that is not the property.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='        if (!wordchar(before) && !wordchar(substr(line, start + RLENGTH, 1))) {'
mutant='        if (!wordchar(substr(line, start + RLENGTH, 1))) {'

n="$(grep -cF -- "${anchor}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
  echo "gcpb-c-the-leading-boundary-check-is-deleted: expected exactly one boundary test in ${f}; found" >&2
  echo "                                             ${n}. The recogniser has been reshaped — re-author." >&2
  exit 1
fi

A="${anchor}" B="${mutant}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "gcpb-c-the-leading-boundary-check-is-deleted: the leading test survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- "${mutant}" "${f}"; then
  echo "gcpb-c-the-leading-boundary-check-is-deleted: the mutated test is not in the file" >&2
  exit 1
fi
if ! grep -qF -- '        if (start > 1) before = substr(line, start - 1, 1)' "${f}"; then
  echo "gcpb-c-the-leading-boundary-check-is-deleted: the absent-neighbour guard was altered too. This" >&2
  echo "                                             mutant deletes the TEST and must leave the guard" >&2
  echo "                                             standing, or a RED cannot attribute to the test." >&2
  exit 1
fi

probe="$(mktemp -d)"
out="$(sh "${f}" --check --root "${probe}" 2>&1 || true)"
rm -rf "${probe}"
case "${out}" in
*"CENSUS: CANNOT ANSWER"*) ;;
*)
  echo "gcpb-c-the-leading-boundary-check-is-deleted: the mutated census does not run to its own END —" >&2
  echo "                                             it answered: ${out}" >&2
  echo "                                             A broken program reds every arm for the wrong reason." >&2
  exit 1
  ;;
esac
echo "mutant applied: the leading boundary check is deleted; any id-shaped token is a citation"
