#!/usr/bin/env sh
# MUTANT (G-CIT-i) — the census stops enforcing the exam control's OWN ceiling: however many exemptions
# parse out of the control, it exempts them and answers.
#
# THE CEILING IS WHAT MAKES THE HATCH TEMPORARY. `maxKnown` exists in the exam because a list of ids that
# may be cited with no row is exactly the kind of list that grows: it is capped, it may only shrink, and
# raising it is a `gates/` diff that must carry its reason into a change log. A census that reads the list
# and ignores the cap has taken the mechanism and left the discipline behind.
#
# AND THE REASON IT MATTERS HERE IS NOT THE POLICY, IT IS THE PARSE. The census does not maintain the list;
# it re-derives it from a Go source file by pattern. If that file is renamed, reformatted, its map split in
# two, or its shape changed by an unrelated edit, the parse can start matching things that are not
# declarations — and the FIRST observable symptom is that more ids parse than the control itself admits.
# With the ceiling gone, the census's answer to "I am reading something I do not understand" is to exempt
# whatever it found and print `violations=0`. The two available guesses are not symmetric: refusing to
# answer is loud and costs a person one look; guessing leniently is silent and is how an exemption list
# becomes permanent.
#
# DELETING IT IS A DEFECT SOMEONE SHIPS: the exam enforces the same cap in Go, so this check reads as a
# duplicate. It is not — the exam's copy protects the exam's own map, and this one protects THIS parse of
# it, which is the thing that can be wrong while the map is fine.
#
# NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE (the census scans `gates/*/mutants/*.sh`).
#
# VERIFIED AGAINST CODE: the anchor is the ceiling test itself; the post-conditions assert the two
# anti-vacuity floors and the exemption's own parse survive, so a RED attributes to the ceiling.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

n_ceiling="$(grep -cF -- '    if (maxknown >= 0 && nknown > maxknown) {' "${f}" || true)"
if [ "${n_ceiling}" -ne 1 ]; then
  echo "gcit-i-the-control-ceiling-is-not-enforced: expected exactly one ceiling test in ${f}; found" >&2
  echo "                                           ${n_ceiling}. The END block has been reshaped —" >&2
  echo "                                           re-author this mutant." >&2
  exit 1
fi

perl -0pi -e 's/\Q    if (maxknown >= 0 && nknown > maxknown) {\E\n.*?\n    \}\n//s' "${f}"

if grep -qF -- 'nknown > maxknown' "${f}"; then
  echo "gcit-i-the-control-ceiling-is-not-enforced: the ceiling survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- 'if (index(line, "const maxKnown = ") == 1) maxknown = substr(line, 18) + 0' "${f}"; then
  echo "gcit-i-the-control-ceiling-is-not-enforced: the ceiling is no longer even READ out of the control." >&2
  echo "                                           This mutant stops it being ENFORCED; a RED must attribute" >&2
  echo "                                           to that and not to a broken parse." >&2
  exit 1
fi
if ! grep -qF -- 'if (nrows < MINROWS) {' "${f}" || ! grep -qF -- 'if (ncited < MINCITED) {' "${f}"; then
  echo "gcit-i-the-control-ceiling-is-not-enforced: an anti-vacuity floor was removed too — those are SIBLING" >&2
  echo "                                           mutants, and G-CIT-f would red instead." >&2
  exit 1
fi
echo "mutant applied: the census exempts however many ids parse, past the exam control's own ceiling"
