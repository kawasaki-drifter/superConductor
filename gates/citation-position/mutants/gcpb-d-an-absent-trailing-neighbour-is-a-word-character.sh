#!/usr/bin/env sh
# MUTANT (G-CPB-d) — the MIRROR of the shipped defect: the trailing side requires a byte to exist, so an
# id that ENDS a line is not a citation. CONTRACT.md §5 mutant 4.
#
# WHY IT IS A DEFECT SOMEONE SHIPS, and it is the same author error one side over. The trailing half is
# right today only because an index PAST the end of a string genuinely returns the empty string — an
# accident of the language, not a decision anyone made. An author who writes the rule as "the id must be
# followed by a delimiter" gets exactly this, and it is invisible in every ordinary corpus: it loses only
# the citations that end a line, and it loses them SILENTLY, which is the same blindness as the finding
# with the axis flipped.
#
# NO ID-SHAPED TOKEN WITH NO LEDGER ROW IS WRITTEN AS A LITERAL IN THIS FILE — the census scans
# `gates/*/mutants/*.sh`. The ids named in prose all have rows.
#
# VERIFIED AGAINST CODE, NEVER COMMENTS: exactly one boundary test before the edit; after it the trailing
# side must demand a non-empty byte, the LEADING guard must survive (or a RED attributes to the wrong
# side), and the census must still run to its own END.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='        if (!wordchar(before) && !wordchar(substr(line, start + RLENGTH, 1))) {'
mutant='        after = substr(line, start + RLENGTH, 1)
        if (!wordchar(before) && after != "" && !wordchar(after)) {'

n="$(grep -cF -- "${anchor}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
  echo "gcpb-d-an-absent-trailing-neighbour-is-a-word-character: expected exactly one boundary test in" >&2
  echo "                                                        ${f}; found ${n}. Re-author." >&2
  exit 1
fi

A="${anchor}" B="${mutant}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "gcpb-d-an-absent-trailing-neighbour-is-a-word-character: the original test survived — did not apply" >&2
  exit 1
fi
if ! grep -qF -- '        if (!wordchar(before) && after != "" && !wordchar(after)) {' "${f}"; then
  echo "gcpb-d-an-absent-trailing-neighbour-is-a-word-character: the mutated test is not in the file" >&2
  exit 1
fi
if ! grep -qF -- '        if (start > 1) before = substr(line, start - 1, 1)' "${f}"; then
  echo "gcpb-d-an-absent-trailing-neighbour-is-a-word-character: the leading guard was altered too. This" >&2
  echo "                                                        mutant is the TRAILING mirror and must" >&2
  echo "                                                        leave the leading side standing." >&2
  exit 1
fi

probe="$(mktemp -d)"
out="$(sh "${f}" --check --root "${probe}" 2>&1 || true)"
rm -rf "${probe}"
case "${out}" in
*"CENSUS: CANNOT ANSWER"*) ;;
*)
  echo "gcpb-d-an-absent-trailing-neighbour-is-a-word-character: the mutated census does not run to its" >&2
  echo "                                                        own END — it answered: ${out}" >&2
  exit 1
  ;;
esac
echo "mutant applied: a citation that ends a line is refused, because absence is read as a word character"
