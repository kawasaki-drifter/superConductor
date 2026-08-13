#!/usr/bin/env sh
# MUTANT — G0.10: the META-GATE CARRIER observation is DELETED from the `tripwire` recipe.
#
# This is the OPEN-FINDINGS 24TRIP-P17 RESIDUAL reproduced on the carrier watcher — the OPEN HOLE REVIEW-r118
# recorded and r119 closed. G0.12 (TestG12_FrozenLedgerDeltaDetectorIsCarried) is the meta-gate that holds the
# recipe to CARRYING the 24SPILL-P21 frozen-ledger delta detector as a per-round tripwire. G0.12 itself lives
# in gates/D0 and was observed by NOTHING per round for the same reason G0.9/G0.10/G0.11 were (the full
# gates/D0 package is avoided; TestG03c temp-commits) — so the guard on the frozen-ledger carrier was itself
# uncarried, the camouflage one level up from 24TRIP-P16. r119 added the dedicated scoped `obs` line; this
# mutant removes it again.
#
# NOTE THE DISTINCTION from g12-delete-the-frozen-ledger-observation: THAT mutant deletes the frozen-ledger
# tripwire itself (and G0.12 reds). THIS mutant deletes the per-round OBSERVATION OF G0.12, leaving the
# frozen-ledger tripwire in place — the residual 24TRIP-P17 named, that G0.12 was a watcher nothing watched.
#
# WHICH GATE CATCHES IT. The line is DECLARED in g10's declaredIndex, so G0.10 (membership) reds "the recipe
# makes NO observation for declared tripwire 'meta-gate-carrier …'". The `.gate` is TestG10: a missing
# per-round observation is a membership fact.
#
# FAITHFUL, NOT ADJACENT. The whole observation goes (the exact three physical lines).
#
# Anchors go through the ENVIRONMENT, not shell interpolation into the perl program, so perl cannot expand
# `${...}`-shaped text out of the anchor before it is a pattern (measured on g07-observer-accepts-a-shortfall).
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

observation='    obs --label "meta-gate-carrier (D0 index-integrity layer, 24TRIP-P17 residual)" --want 1 \
        --run '"'"'TestG12_FrozenLedgerDeltaDetectorIsCarried'"'"' --pkg ./gates/D0/ \
        --teeth '"'"'g12-delete-the-frozen-ledger-observation'"'"'
'

if ! grep -qF -- 'obs --label "meta-gate-carrier (D0 index-integrity layer, 24TRIP-P17 residual)" --want 1' "${f}"; then
  echo "mutant g10-delete-carrier: the meta-gate-carrier observation was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${observation}" perl -0pi -e 's|\Q$ENV{A}\E||' "${f}"

# Verify against the file's BYTES. A mutant that mutates nothing and reports success is docs/04 #3, and one
# of the first ten mutants written here did exactly that.
if grep -qF -- 'meta-gate-carrier (D0 index-integrity layer, 24TRIP-P17 residual)' "${f}"; then
  echo "mutant g10-delete-carrier: the observation is STILL in the recipe — nothing was mutated" >&2
  exit 1
fi
# It must take ONLY that observation — the referent neighbour above and the worthalook line below must survive.
if ! grep -qF -- 'obs --label "meta-gate-referent (D0 index-integrity layer, 24TRIP-P17 residual)"' "${f}"; then
  echo "mutant g10-delete-carrier: the deletion took the referent neighbour with it — the mutation is not the defect" >&2
  exit 1
fi
if ! grep -qF -- 'obs --label "worthalook-pull-only"' "${f}"; then
  echo "mutant g10-delete-carrier: the deletion took the following worthalook observation with it — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: the D0 frozen-ledger-carrier meta-gate (G0.12) is no longer observed per round"
