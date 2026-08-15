#!/usr/bin/env sh
# MUTANT (G-CIT-g, the ADMIT half) — the separator set is narrowed to the em dash alone, so a declaration
# written with an ASCII hyphen or an en dash is MALFORMED. CONTRACT.md §5 mutant 4, direction two of two.
#
# TIGHTENING IS THE DEFECT NOBODY REPORTS, and it is the more dangerous of the pair. The author writes the
# matcher against the one spelling they themselves type — an em dash, because that is what the contract's
# worked example uses — and the form becomes a shibboleth. The citer who types `-` on a US keyboard is told
# MALFORMED, cannot see WHICH of the four conditions failed, and does the thing `24TRIP-P20` is about: gives
# up on the declaration and lands the citation anyway, or deletes the honest forward reference. The remedy
# the whole unit exists to provide is unavailable again, and no corpus that only ever contains em dashes can
# notice.
#
# THIS IS WHY THE ADMIT HALF OF G-CIT-g IS AN ARM. A census graded only on inputs it must REFUSE can be
# arbitrarily too strict; that is the same law as G-CIT-d's boundary case, one axis over — a floor is a
# DISTANCE, and so is a grammar.
#
# THE MARKER, THE ID SHAPE, THE FLOORS AND THE WINDOW ARE LEFT STANDING, asserted below, so a RED attributes
# to the SEPARATOR SET. Measured: under this mutation G-CIT-a, G-CIT-c, G-CIT-d and G-CIT-e stay GREEN —
# every one of them writes its declaration with an em dash — and only G-CIT-g reds. That is precisely the
# blindness the arm was authored against: the property is invisible to every fixture that speaks one
# spelling.
#
# NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE (the census scans `gates/*/mutants/*.sh`).
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='    if (!match(rest, "^[ \t]+(—|–|-)[ \t]+")) return'
replacement='    if (!match(rest, "^[ \t]+(—)[ \t]+")) return'

n_sep="$(grep -cF -- "${anchor}" "${f}" || true)"
if [ "${n_sep}" -ne 1 ]; then
  echo "gcit-g-only-the-em-dash-separates: expected exactly one separator test in ${f}; found ${n_sep}." >&2
  echo "                                  readdecl has been reshaped — re-author this mutant." >&2
  exit 1
fi

A="${anchor}" B="${replacement}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "gcit-g-only-the-em-dash-separates: the three-separator set survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- "${replacement}" "${f}"; then
  echo "gcit-g-only-the-em-dash-separates: the narrowed separator test was not inserted" >&2
  exit 1
fi
if ! grep -qF -- 'if (length(subj) >= MINBYTES && words(subj) >= MINWORDS) RD_STATE = "decl"' "${f}"; then
  echo "gcit-g-only-the-em-dash-separates: the subject floors were altered too. This mutant must leave every" >&2
  echo "                                  other axis of the form standing, or a RED cannot attribute to the" >&2
  echo "                                  separator set." >&2
  exit 1
fi
if ! grep -qF -- 'p = index(L[i], "PROSPECTIVE:")' "${f}"; then
  echo "gcit-g-only-the-em-dash-separates: the marker match was altered too — same reason." >&2
  exit 1
fi
echo "mutant applied: only an em dash separates, so a hyphen or en dash declaration is MALFORMED"
