#!/usr/bin/env sh
# MUTANT (G-CIT-d) — the subject floor is dropped: a bare `PROSPECTIVE:` marker naming an id declares, with
# no separator, no subject, no words. CONTRACT.md §5 mutant 3.
#
# THE ESCAPE HATCH BECOMES ONE WORD, and that is the sentence `24LEDGER-P1` was filed about: "recorded" was
# satisfied by WRITING THE STRING SOMEWHERE, and two findings sat in no lane for four commits because of it.
# A declaration whose subject may be empty is the same act with a new spelling — the citer types the marker,
# the census counts a declaration, and nothing was said about what the successor finding IS, so when a row
# eventually arrives at that number there is nothing to re-point the citation against. This is also the
# naive implementation, i.e. the one that gets written: "if the line carries the marker and an id, it is a
# declaration."
#
# BOTH FLOORS GO, AND THE SEPARATOR WITH THEM — deliberately, because that is what makes a BARE marker
# declare, which is the case the contract names. A byte floor alone is satisfied by one long token; a word
# floor alone by four one-letter words; either alone leaves the hatch nearly as wide.
#
# THE MARKER MATCH AND THE ID SHAPE ARE LEFT STANDING, asserted below. A mutant that also loosened those
# would be indistinguishable from "the census stopped reading a form at all", and G-CIT-g would red with
# G-CIT-d, which certifies neither. Measured: under this mutation G-CIT-g stays GREEN — all nine spellings
# still read, all five near-misses still refused — so the RED attributes to the FLOOR alone.
#
# NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE (the census scans `gates/*/mutants/*.sh`).
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='    if (!match(rest, "^[ \t]+(—|–|-)[ \t]+")) return
    subj = trim(substr(rest, RLENGTH + 1))
    if (length(subj) >= MINBYTES && words(subj) >= MINWORDS) RD_STATE = "decl"'
replacement='    RD_STATE = "decl"'

n_floor="$(grep -cF -- 'if (length(subj) >= MINBYTES && words(subj) >= MINWORDS) RD_STATE = "decl"' "${f}" || true)"
if [ "${n_floor}" -ne 1 ]; then
  echo "gcit-d-any-marker-with-an-id-declares: expected exactly one subject-floor test in ${f}; found" >&2
  echo "                                      ${n_floor}. readdecl has been reshaped — re-author this mutant." >&2
  exit 1
fi

A="${anchor}" B="${replacement}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- 'MINBYTES && words(subj) >= MINWORDS' "${f}"; then
  echo "gcit-d-any-marker-with-an-id-declares: the subject floor survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- '    RD_STATE = "decl"' "${f}"; then
  echo "gcit-d-any-marker-with-an-id-declares: the unconditional declaration was not inserted" >&2
  exit 1
fi
if ! grep -qF -- 'p = index(L[i], "PROSPECTIVE:")' "${f}"; then
  echo "gcit-d-any-marker-with-an-id-declares: the MARKER match was altered too. This mutant must leave it" >&2
  echo "                                      standing, or a RED cannot attribute to the subject floor." >&2
  exit 1
fi
if ! grep -qF -- 'if (!match(rest, "^" IDRE)) return' "${f}"; then
  echo "gcit-d-any-marker-with-an-id-declares: the id-shape requirement was altered too — same reason." >&2
  exit 1
fi
echo "mutant applied: a bare PROSPECTIVE marker naming an id declares — no separator, no subject, no words"
