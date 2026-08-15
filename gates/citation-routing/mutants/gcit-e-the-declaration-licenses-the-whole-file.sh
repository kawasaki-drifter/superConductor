#!/usr/bin/env sh
# MUTANT (G-CIT-e) — the declaration is read at FILE granularity: one `PROSPECTIVE:` line anywhere in a file
# licenses every citation of that id anywhere else in it. CONTRACT.md §5 mutant 1.
#
# THIS IS THE DEFECT SOMEONE SHIPS, not a contrivance: `G0.9` — the control this census stands beside, and
# the obvious thing to copy — resolves declarations at FILE granularity today, and gates/D0/CONTRACT.md's
# r133 change log records that as the sanctioned difference between them. A builder writing the census by
# reading the control writes this, and every other arm stays green: G-CIT-a still admits, G-CIT-b still
# refuses, G-CIT-c still collides, the floors still hold, the seam still aborts. The ONLY thing lost is that
# a citation someone adds later to a file that already carries a declaration inherits a judgement nobody
# made about it — a licence attached to a neighbourhood, which is the scope shape this project has paid for
# repeatedly (24GROUND-P18 HOLE 2: the warrant resolved the UNIT and not the ARM).
#
# NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE. The census scans `gates/*/mutants/*.sh`, so a
# literal id here would be a REAL citation in the standing corpus and this mutant would red a sibling gate
# merely by existing — docs/04 #3, and the reviewer's own recorded failure inside this very mechanism.
#
# VERIFIED AGAINST CODE, NEVER COMMENTS: the anchor is the site-window CONDITION itself, matched with its
# punctuation and required to occur exactly once; the post-conditions assert the window is gone AND that the
# declaration reader (`readdecl`) and the collision check are untouched, so a RED attributes to SCOPE and not
# to "declarations stopped being read at all".
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='            if (((i in D) && D[i] == id) || (((i - 1) in D) && D[i - 1] == id)) continue'
replacement='            filedecl = 0
            for (q = 1; q <= n; q++) if ((q in D) && D[q] == id) filedecl = 1
            if (filedecl) continue'

n_anchor="$(grep -cF -- "${anchor}" "${f}" || true)"
if [ "${n_anchor}" -ne 1 ]; then
  echo "gcit-e-the-declaration-licenses-the-whole-file: expected exactly one site-window condition in" >&2
  echo "                                               ${f}; found ${n_anchor}. The census's scope test has" >&2
  echo "                                               been reshaped — re-author this mutant." >&2
  exit 1
fi

A="${anchor}" B="${replacement}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "gcit-e-the-declaration-licenses-the-whole-file: the site window survived — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- 'for (q = 1; q <= n; q++) if ((q in D) && D[q] == id) filedecl = 1' "${f}"; then
  echo "gcit-e-the-declaration-licenses-the-whole-file: the file-wide scan was not inserted" >&2
  exit 1
fi
if ! grep -qF -- 'if (length(subj) >= MINBYTES && words(subj) >= MINWORDS) RD_STATE = "decl"' "${f}"; then
  echo "gcit-e-the-declaration-licenses-the-whole-file: the declaration READER was altered too. This mutant" >&2
  echo "                                               must leave it standing, or a RED cannot attribute to" >&2
  echo "                                               scope." >&2
  exit 1
fi
if ! grep -qF -- 'if ((i in D) && (D[i] in rows)) emit("COLLIDES", D[i], rel, i)' "${f}"; then
  echo "gcit-e-the-declaration-licenses-the-whole-file: the coexistence check was altered too — same reason." >&2
  exit 1
fi
echo "mutant applied: a declaration licenses every citation of its id anywhere in the same file"
