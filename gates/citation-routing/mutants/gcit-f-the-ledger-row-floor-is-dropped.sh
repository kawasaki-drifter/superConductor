#!/usr/bin/env sh
# MUTANT (G-CIT-f) — the ledger-row anti-vacuity floor is removed: a census whose ROW PARSER reads almost
# nothing answers anyway. CONTRACT.md §5 mutant 5, the second floor.
#
# WHY THIS IS A SEPARATE MUTANT AND NOT A DUPLICATE. The two floors guard two different failures, and each
# is invisible to the other's fixture. The cited-id floor catches a WALK that reached no files. This one
# catches a PARSER that reached the ledger and misread it — a row shape that moved, a heading row, a table
# reformatted, `OPEN-FINDINGS.md` gaining a second table. Its failure direction is the loud one (every
# citation reported UNROUTED, which someone notices in a minute), and that is exactly why the floor gets
# deleted: it looks redundant next to a symptom that screams. It is not, because the same parser one
# character further wrong reports NOTHING unrouted, and that failure is silent.
#
# `G0.9` CARRIES THE SAME FLOOR AT THE SAME VALUE — "a parser that reads no rows would report every citation
# unrouted; one that reads them wrongly would report none. Either way it is not observing." The census
# standing beside it without one would be the looser of the two controls on the one axis where they are
# supposed to agree.
#
# THE CITED-ID FLOOR AND THE UNREADABLE-LEDGER PATH ARE LEFT STANDING, asserted below. Measured: under this
# mutation only the first G-CIT-f case (a 3-row ledger) reds — it exits 1 with 22 UNROUTED lines instead of
# refusing to answer — and the other two stay green.
#
# NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE (the census scans `gates/*/mutants/*.sh`).
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

n_floor="$(grep -cF -- '    if (nrows < MINROWS) {' "${f}" || true)"
if [ "${n_floor}" -ne 1 ]; then
  echo "gcit-f-the-ledger-row-floor-is-dropped: expected exactly one ledger-row floor in ${f}; found" >&2
  echo "                                       ${n_floor}. The END block has been reshaped — re-author this" >&2
  echo "                                       mutant." >&2
  exit 1
fi

perl -0pi -e 's/\Q    if (nrows < MINROWS) {\E\n.*?\n    \}\n//s' "${f}"

if grep -qF -- 'if (nrows < MINROWS)' "${f}"; then
  echo "gcit-f-the-ledger-row-floor-is-dropped: the floor survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- 'if (ncited < MINCITED) {' "${f}"; then
  echo "gcit-f-the-ledger-row-floor-is-dropped: the CITED-ID floor was removed too. This mutant must leave it" >&2
  echo "                                       standing, or a RED cannot attribute to the ledger-row floor." >&2
  exit 1
fi
if ! grep -qF -- 'if (s ~ ("^" IDRE "$") && !(s in rows)) {' "${f}"; then
  echo "gcit-f-the-ledger-row-floor-is-dropped: the row parser itself was altered too — the gate would then" >&2
  echo "                                       red for a broken parse rather than for the missing floor." >&2
  exit 1
fi
if ! grep -qF -- 'print "CENSUS: CANNOT ANSWER — " bad' "${f}"; then
  echo "gcit-f-the-ledger-row-floor-is-dropped: the unreadable-ledger path was removed too — same reason." >&2
  exit 1
fi
echo "mutant applied: a census whose row parser reads almost nothing answers anyway"
