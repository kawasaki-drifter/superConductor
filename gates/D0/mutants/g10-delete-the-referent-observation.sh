#!/usr/bin/env sh
# MUTANT — G0.10: the META-GATE REFERENT observation is DELETED from the `tripwire` recipe.
#
# This is the OPEN-FINDINGS 24TRIP-P17 RESIDUAL reproduced on the referent watcher — the OPEN HOLE REVIEW-r118
# recorded and r119 closed. G0.11 (TestG11_EveryTripwireDeclaresWhatItObserves) is the meta-gate that holds
# every tripwire index line to the test it ACTUALLY selects (so a `--run` repointed at a same-count neighbour
# cannot keep the line's name and change its meaning). It lives in gates/D0 and was observed by NOTHING per
# round for the same reason G0.9/G0.10 were (the full gates/D0 package is avoided; TestG03c temp-commits).
# r119 added the dedicated scoped `obs` line; this mutant removes it again.
#
# WHICH GATE CATCHES IT. The line is DECLARED in g10's declaredIndex, so G0.10 (membership) reds "the recipe
# makes NO observation for declared tripwire 'meta-gate-referent …'" — the `.gate` for this mutant is TestG10,
# because a MISSING per-round observation is a membership fact, and G0.10 owns membership. (G0.11 itself is
# unaffected by its own line's deletion; the layer is guarded by G0.10, which is why G0.10 is the one made
# per-round-observed and load-bearing.)
#
# FAITHFUL, NOT ADJACENT. The whole observation goes (the exact three physical lines). A corruption would be
# judged by G0.7/G0.11 over the lines that are PRESENT and prove nothing about membership.
#
# Anchors go through the ENVIRONMENT, not shell interpolation into the perl program, so perl cannot expand
# `${...}`-shaped text out of the anchor before it is a pattern (measured on g07-observer-accepts-a-shortfall).
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

observation='    obs --label "meta-gate-referent (D0 index-integrity layer, 24TRIP-P17 residual)" --want 1 \
        --run '"'"'TestG11_EveryTripwireDeclaresWhatItObserves'"'"' --pkg ./gates/D0/ \
        --teeth '"'"'g11-repoint-a-tripwire-run'"'"'
'

if ! grep -qF -- 'obs --label "meta-gate-referent (D0 index-integrity layer, 24TRIP-P17 residual)" --want 1' "${f}"; then
  echo "mutant g10-delete-referent: the meta-gate-referent observation was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${observation}" perl -0pi -e 's|\Q$ENV{A}\E||' "${f}"

# Verify against the file's BYTES. A mutant that mutates nothing and reports success is docs/04 #3, and one
# of the first ten mutants written here did exactly that.
if grep -qF -- 'meta-gate-referent (D0 index-integrity layer, 24TRIP-P17 residual)' "${f}"; then
  echo "mutant g10-delete-referent: the observation is STILL in the recipe — nothing was mutated" >&2
  exit 1
fi
# It must take ONLY that observation — the membership neighbour above and the carrier line below must survive.
if ! grep -qF -- 'obs --label "meta-gate-membership (D0 index-integrity layer, 24TRIP-P17 residual)"' "${f}"; then
  echo "mutant g10-delete-referent: the deletion took the membership neighbour with it — the mutation is not the defect" >&2
  exit 1
fi
if ! grep -qF -- 'obs --label "meta-gate-carrier (D0 index-integrity layer, 24TRIP-P17 residual)"' "${f}"; then
  echo "mutant g10-delete-referent: the deletion took the carrier neighbour with it — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: the D0 index-referent meta-gate (G0.11) is no longer observed per round"
