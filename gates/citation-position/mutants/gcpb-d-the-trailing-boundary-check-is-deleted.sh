#!/usr/bin/env sh
# MUTANT (G-CPB-d) — the TRAILING boundary check is deleted: an id-shaped token is a citation whatever
# byte follows it. CONTRACT.md §5 mutant 2.
#
# OWED SEPARATELY FROM MUTANT 1, AND THE CONTRACT SAYS WHY. The finding measured that the accepted
# sibling gate stays `ok` with the leading check deleted, with THIS one deleted, with both deleted, and
# with the check CORRECTED — so the trailing half is not covered by the leading half's mutant, and
# `G-CPB-d` is green at HEAD by inheritance rather than by anything that observes it. This mutant is what
# makes that arm evidence. The defect is the same shippable one in the mirror: an id welded to the front
# of a longer word becomes a citation of a finding nobody wrote about.
#
# NO ID-SHAPED TOKEN WITH NO LEDGER ROW IS WRITTEN AS A LITERAL IN THIS FILE — the census scans
# `gates/*/mutants/*.sh`. The ids named in prose all have rows.
#
# VERIFIED AGAINST CODE, NEVER COMMENTS: exactly one boundary test must exist before the edit, the
# trailing clause must be gone after it, the LEADING clause must survive (or a RED could be attributing
# to the wrong half), and the census must still run to its own END.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='        if (!wordchar(before) && !wordchar(substr(line, start + RLENGTH, 1))) {'
mutant='        if (!wordchar(before)) {'

n="$(grep -cF -- "${anchor}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
  echo "gcpb-d-the-trailing-boundary-check-is-deleted: expected exactly one boundary test in ${f}; found" >&2
  echo "                                              ${n}. The recogniser has been reshaped — re-author." >&2
  exit 1
fi

A="${anchor}" B="${mutant}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "gcpb-d-the-trailing-boundary-check-is-deleted: the trailing test survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- "${mutant}" "${f}"; then
  echo "gcpb-d-the-trailing-boundary-check-is-deleted: the mutated test is not in the file" >&2
  exit 1
fi
if ! grep -qF -- '        if (start > 1) before = substr(line, start - 1, 1)' "${f}"; then
  echo "gcpb-d-the-trailing-boundary-check-is-deleted: the leading half was altered too. This mutant must" >&2
  echo "                                              leave it standing, or a RED cannot attribute to the" >&2
  echo "                                              trailing half." >&2
  exit 1
fi

probe="$(mktemp -d)"
out="$(sh "${f}" --check --root "${probe}" 2>&1 || true)"
rm -rf "${probe}"
case "${out}" in
*"CENSUS: CANNOT ANSWER"*) ;;
*)
  echo "gcpb-d-the-trailing-boundary-check-is-deleted: the mutated census does not run to its own END —" >&2
  echo "                                              it answered: ${out}" >&2
  exit 1
  ;;
esac
echo "mutant applied: the trailing boundary check is deleted; a token welded to a following word is cited"
