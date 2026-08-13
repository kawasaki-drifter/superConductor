#!/usr/bin/env sh
# MUTANT — G0.10: the META-GATE MEMBERSHIP observation is DELETED from the `tripwire` recipe.
#
# This is the OPEN-FINDINGS 24TRIP-P17 RESIDUAL reproduced exactly — the OPEN HOLE REVIEW-r118 recorded and
# r119 closed. G0.10 (TestG10_EverySection3TripwireHasALine) is the meta-gate that holds the tripwire index
# to its reviewer-typed declaration; it lives in gates/D0, and the whole gates/D0 package is avoided every
# round because a DIFFERENT D0 test (TestG03c) drives the mutant runner and temp-commits. So G0.10 was
# observed by NOTHING per round — the exact camouflage class G0.9 was in, one meta-gate over. r119 added the
# dedicated scoped `obs` line; this mutant removes it again, the way a person deletes an observation they
# think `just gates` already covers.
#
# WHICH GATE CATCHES IT, and why the fix terminates the treadmill. The line is DECLARED in g10's
# declaredIndex, so after the deletion the declaration is unobserved and G0.10 (membership) reds "the recipe
# makes NO observation for declared tripwire 'meta-gate-membership …'". Note the closure: this deletes the
# very line that RUNS G0.10 per round, and G0.10 — run by this mutant's `.gate` — still catches it, because
# the run that removes the line is the run that objects. The only silent removal left is a SYMMETRIC edit
# that also deletes the declaredIndex entry, which is a FROZEN-gate edit under PROMPT-REVIEW §4 +
# gates/D0/CONTRACT.md's change log — the honest bound, not a mechanical hole.
#
# FAITHFUL, NOT ADJACENT. The whole observation goes (the exact three physical lines). A corruption of the
# line instead would be judged by G0.7/G0.11, which read the lines that are PRESENT, and would prove nothing
# about membership. Removing the observation while its declaration stands is precisely the state G0.10 owns.
#
# Anchors go through the ENVIRONMENT, not shell interpolation into the perl program, so perl cannot expand
# `${...}`-shaped text out of the anchor before it is a pattern (measured on g07-observer-accepts-a-shortfall).
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

observation='    obs --label "meta-gate-membership (D0 index-integrity layer, 24TRIP-P17 residual)" --want 1 \
        --run '"'"'TestG10_EverySection3TripwireHasALine'"'"' --pkg ./gates/D0/ \
        --teeth '"'"'g10-delete-a-tripwire-line'"'"'
'

if ! grep -qF -- 'obs --label "meta-gate-membership (D0 index-integrity layer, 24TRIP-P17 residual)" --want 1' "${f}"; then
  echo "mutant g10-delete-membership: the meta-gate-membership observation was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${observation}" perl -0pi -e 's|\Q$ENV{A}\E||' "${f}"

# Verify against the file's BYTES. A mutant that mutates nothing and reports success is docs/04 #3, and one
# of the first ten mutants written here did exactly that.
if grep -qF -- 'meta-gate-membership (D0 index-integrity layer, 24TRIP-P17 residual)' "${f}"; then
  echo "mutant g10-delete-membership: the observation is STILL in the recipe — nothing was mutated" >&2
  exit 1
fi
# It must take ONLY that observation — the finding-routing neighbour above and the referent line below must
# survive, or the mutation is a blunt deletion and not the defect.
if ! grep -qF -- 'obs --label "finding-routing-integrity (24LEDGER-P1 meta-gate)"' "${f}"; then
  echo "mutant g10-delete-membership: the deletion took the finding-routing neighbour with it — the mutation is not the defect" >&2
  exit 1
fi
if ! grep -qF -- 'obs --label "meta-gate-referent (D0 index-integrity layer, 24TRIP-P17 residual)"' "${f}"; then
  echo "mutant g10-delete-membership: the deletion took the referent neighbour with it — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: the D0 index-membership meta-gate (G0.10) is no longer observed per round"
