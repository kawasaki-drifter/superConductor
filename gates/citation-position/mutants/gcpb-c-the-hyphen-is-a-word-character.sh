#!/usr/bin/env sh
# MUTANT (G-CPB-c) — the boundary rule is widened by ONE BYTE CLASS: the ASCII hyphen counts as a word
# character. CONTRACT.md §5 mutant 5.
#
# WHY THE HYPHEN AND WHY IT IS SHIPPABLE. A finding id CONTAINS a hyphen, so an author hardening the
# recogniser reaches for it as an id-ish byte without noticing that the character class is asked only
# about the NEIGHBOURS. The result is a matcher that is wrong in ONE DIRECTION ONLY — it still refuses
# everything it refused before, and it now silently refuses a citation written after a list marker or a
# dash. A corpus that exercises the other direction passes it forever, which is the sibling unit's own
# mutant 4 one axis over.
#
# IT IS NARROW BY DESIGN, and that is what it is for: mutants 1 and 2 delete the rule, this one MOVES it
# by a byte. A gate that only catches deletion is a gate that certifies "some check exists here".
#
# NO ID-SHAPED TOKEN WITH NO LEDGER ROW IS WRITTEN AS A LITERAL IN THIS FILE — the census scans
# `gates/*/mutants/*.sh`. The ids named in prose all have rows.
#
# VERIFIED AGAINST CODE, NEVER COMMENTS: exactly one character class before the edit, the widened class
# after it, the boundary TEST and the absent-neighbour guard both untouched, and the census still running
# to its own END.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='    return (c ~ /[A-Za-z0-9_]/)'
mutant='    return (c ~ /[A-Za-z0-9_-]/)'

n="$(grep -cF -- "${anchor}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
  echo "gcpb-c-the-hyphen-is-a-word-character: expected exactly one word-character class in ${f}; found" >&2
  echo "                                      ${n}. The recogniser has been reshaped — re-author." >&2
  exit 1
fi

A="${anchor}" B="${mutant}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "gcpb-c-the-hyphen-is-a-word-character: the original class survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- "${mutant}" "${f}"; then
  echo "gcpb-c-the-hyphen-is-a-word-character: the widened class is not in the file" >&2
  exit 1
fi
if ! grep -qF -- '        if (start > 1) before = substr(line, start - 1, 1)' "${f}"; then
  echo "gcpb-c-the-hyphen-is-a-word-character: the absent-neighbour guard was altered too. This mutant" >&2
  echo "                                      widens the CLASS and must leave the position rule standing." >&2
  exit 1
fi
if ! grep -qF -- '        if (!wordchar(before) && !wordchar(substr(line, start + RLENGTH, 1))) {' "${f}"; then
  echo "gcpb-c-the-hyphen-is-a-word-character: the boundary test was altered too — same reason." >&2
  exit 1
fi

probe="$(mktemp -d)"
out="$(sh "${f}" --check --root "${probe}" 2>&1 || true)"
rm -rf "${probe}"
case "${out}" in
*"CENSUS: CANNOT ANSWER"*) ;;
*)
  echo "gcpb-c-the-hyphen-is-a-word-character: the mutated census does not run to its own END — it" >&2
  echo "                                      answered: ${out}" >&2
  exit 1
  ;;
esac
echo "mutant applied: the ASCII hyphen is a word character, so a citation after a dash is refused"
