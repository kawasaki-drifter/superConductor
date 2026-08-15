#!/usr/bin/env sh
# MUTANT (G-CIT-f) — the cited-id anti-vacuity floor is removed: a census that finds NO citations at all
# prints `violations=0` and exits 0. CONTRACT.md §5 mutant 5.
#
# A CENSUS THAT SCANS NOTHING REPORTS SUCCESS FOREVER. This is `G0.9`'s own recorded law and it is not
# hypothetical here: this walk resolves `find` from the ambient PATH, prunes three directory names, filters
# on ten extensions, and runs over whatever `--root` it is handed. Any one of those going wrong — a rename,
# a prune that swallows a subtree, a root that points one directory too deep, `find` behaving differently on
# another box — produces an empty input set, and without this floor the answer is a clean green summary
# indistinguishable from a healthy tree. The tripwire then certifies the round on it, which is the exact
# failure this project measured when `go test -run` matching NO test exited 0 and a whole EFFECT tripwire
# was silently retired while its index line kept printing (24TRIP-P6).
#
# THE FLOOR IS NOT DEFENSIVE PROGRAMMING, IT IS THE OBSERVATION. Dropping it is the change someone makes the
# first time the census is pointed at a small tree and refuses to answer: it reads as a false alarm, and the
# reason it is not is invisible from that vantage.
#
# THE OTHER FLOOR AND THE UNREADABLE-LEDGER PATH ARE LEFT STANDING, asserted below, so a RED attributes to
# THIS floor. Measured: under this mutation only the third G-CIT-f case (a tree with no citing files) reds;
# the 3-row-ledger and absent-ledger cases stay green, which is what makes the attribution mechanical.
#
# NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE (the census scans `gates/*/mutants/*.sh`).
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

n_floor="$(grep -cF -- '    if (ncited < MINCITED) {' "${f}" || true)"
if [ "${n_floor}" -ne 1 ]; then
  echo "gcit-f-the-cited-id-floor-is-dropped: expected exactly one cited-id floor in ${f}; found ${n_floor}." >&2
  echo "                                     The END block has been reshaped — re-author this mutant." >&2
  exit 1
fi

perl -0pi -e 's/\Q    if (ncited < MINCITED) {\E\n.*?\n    \}\n//s' "${f}"

if grep -qF -- 'if (ncited < MINCITED)' "${f}"; then
  echo "gcit-f-the-cited-id-floor-is-dropped: the floor survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- 'if (nrows < MINROWS) {' "${f}"; then
  echo "gcit-f-the-cited-id-floor-is-dropped: the LEDGER-ROW floor was removed too. This mutant must leave" >&2
  echo "                                     it standing, or a RED cannot attribute to the cited-id floor." >&2
  exit 1
fi
if ! grep -qF -- 'printf "CENSUS: cited=%d resolving=%d declared=%d violations=%d\n"' "${f}"; then
  echo "gcit-f-the-cited-id-floor-is-dropped: the summary line was removed too — the gate would then red for" >&2
  echo "                                     an unparseable answer rather than for the missing floor." >&2
  exit 1
fi
if ! grep -qF -- 'for (k = 1; k <= nout; k++) print OUT[k]' "${f}"; then
  echo "gcit-f-the-cited-id-floor-is-dropped: the violation output was removed too — same reason." >&2
  exit 1
fi
echo "mutant applied: a census that finds no citations at all reports violations=0 and exits 0"
