#!/usr/bin/env sh
# MUTANT (G-CIT-c) — the coexistence check is dropped: a declared id that HAS a ledger row is simply
# treated as resolving. CONTRACT.md §5 mutant 2.
#
# THIS IS THE FINDING ITSELF, RESTORED. `24TRIP-P20`'s second half is not "the declaration was ignored" — it
# is that a row filed LATER, by someone else, about something else, satisfied the citation BY NUMBER ALONE.
# The tripwire went green by coincidence and two citations now resolve to the wrong subject, which is
# recorded in that other finding's own row. With this loop gone the census answers exactly the way the tree
# answered then: the id is in `rows`, pass two skips it at the site, nothing else looks, exit 0.
#
# AND IT IS INVISIBLE FROM EVERY OTHER ANGLE. `declared` still counts the declaration, `violations` is still
# 0 for an honest tree, G-CIT-a still admits, G-CIT-b still refuses, G-CIT-e still scopes per site, the seam
# still aborts. The only observation that moves is the one arm written for it — which is why the arm exists
# and why deleting three lines is a defect someone ships rather than theatre.
#
# NO ID-SHAPED TOKEN IS WRITTEN AS A LITERAL IN THIS FILE (the census scans `gates/*/mutants/*.sh`).
#
# VERIFIED AGAINST CODE, NEVER COMMENTS: `COLLIDES` occurs exactly once in the script and it is the emitting
# line; the post-conditions assert it is gone AND that the per-site window and the row parser survive, so a
# RED attributes to coexistence and not to "declarations stopped being read".
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/scripts/citations.sh"

anchor='    for (i = 1; i <= n; i++) {
        if ((i in D) && (D[i] in rows)) emit("COLLIDES", D[i], rel, i)
    }'

n_collides="$(grep -cF -- 'emit("COLLIDES"' "${f}" || true)"
if [ "${n_collides}" -ne 1 ]; then
  echo "gcit-c-a-declared-id-with-a-row-simply-resolves: expected exactly one COLLIDES emission in ${f};" >&2
  echo "                                                found ${n_collides}. The coexistence check has been" >&2
  echo "                                                reshaped — re-author this mutant." >&2
  exit 1
fi

A="${anchor}" perl -0pi -e 's|\Q$ENV{A}\E\n||' "${f}"

if grep -qF -- 'COLLIDES' "${f}"; then
  echo "gcit-c-a-declared-id-with-a-row-simply-resolves: the coexistence check survived — mutation did not" >&2
  echo "                                                apply" >&2
  exit 1
fi
if ! grep -qF -- 'if (((i in D) && D[i] == id) || (((i - 1) in D) && D[i - 1] == id)) continue' "${f}"; then
  echo "gcit-c-a-declared-id-with-a-row-simply-resolves: the per-site window was altered too. This mutant" >&2
  echo "                                                must leave it standing, or a RED cannot attribute to" >&2
  echo "                                                coexistence." >&2
  exit 1
fi
if ! grep -qF -- 'if (s ~ ("^" IDRE "$") && !(s in rows)) {' "${f}"; then
  echo "gcit-c-a-declared-id-with-a-row-simply-resolves: the ledger row parser was altered too — same reason." >&2
  exit 1
fi
echo "mutant applied: a declared id that has a ledger row is treated as resolving, by number alone"
