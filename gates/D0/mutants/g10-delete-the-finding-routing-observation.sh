#!/usr/bin/env sh
# MUTANT — G0.10: the FINDING-ROUTING INTEGRITY observation is DELETED from the `tripwire` recipe.
#
# This is OPEN-FINDINGS 24TRIP-P17 reproduced exactly, and the finding's own history is the mutation: G0.9
# (TestG09_CitedFindingIdsHaveLedgerRows) — the meta-gate that reds when a finding id is cited anywhere in the
# tree with no OPEN-FINDINGS row (it discharges 24LEDGER-P1, the watcher that no finding goes unrouted) — was
# observed by NOTHING per round. It lives in gates/D0, and the whole gates/D0 package is avoided every round
# because a DIFFERENT D0 test (TestG03c) drives the mutant runner and temp-commits. So G0.9 rode RED-and-
# invisible since REVIEW-r101/r105. r118 added the dedicated scoped `obs` line; this mutant removes it again,
# the way a person deletes an observation they think `just gates` already covers.
#
# WHICH GATE CATCHES IT. The line is DECLARED in g10's declaredIndex, so after the deletion the declaration is
# unobserved and G0.10 (membership) reds "the recipe makes NO observation for declared tripwire
# 'finding-routing-integrity (24LEDGER-P1 meta-gate)'". There is deliberately NO dedicated carrier gate (a
# G0.13 analogous to G0.12): the carrier gate would itself be an unobserved gates/D0 meta-gate, moving the
# camouflage rather than removing it, and its "teeth" cannot safely demonstrate this camouflage's premise (that
# the FULL gates/D0 package mutates the tree) without itself mutating the tree. See REVIEW-r118. So this mutant
# certifies the membership binding: the de-camouflage is load-bearing, and its ASYMMETRIC removal is caught.
#
# FAITHFUL, NOT ADJACENT. The whole observation goes (the exact three physical lines). A corruption of the line
# instead would be judged by G0.7/G0.11, which read the lines that are PRESENT, and would prove nothing about
# membership. Removing the observation while its declaration stands is precisely the state G0.10 owns.
#
# Anchors go through the ENVIRONMENT, not shell interpolation into the perl program, so perl cannot expand
# `${...}`-shaped text out of the anchor before it is a pattern (measured on g07-observer-accepts-a-shortfall).
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

observation='    obs --label "finding-routing-integrity (24LEDGER-P1 meta-gate)" --want 1 \
        --run '"'"'TestG09_CitedFindingIdsHaveLedgerRows'"'"' --pkg ./gates/D0/ \
        --teeth '"'"'g09-cite-a-finding-with-no-row'"'"'
'

if ! grep -qF -- 'obs --label "finding-routing-integrity (24LEDGER-P1 meta-gate)" --want 1' "${f}"; then
  echo "mutant g10-delete-finding-routing: the finding-routing observation was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${observation}" perl -0pi -e 's|\Q$ENV{A}\E||' "${f}"

# Verify against the file's BYTES. A mutant that mutates nothing and reports success is docs/04 #3, and one of
# the first ten mutants written here did exactly that.
if grep -qF -- 'finding-routing-integrity (24LEDGER-P1 meta-gate)' "${f}"; then
  echo "mutant g10-delete-finding-routing: the observation is STILL in the recipe — nothing was mutated" >&2
  exit 1
fi
# It must take ONLY that observation — the frozen-ledger neighbour above and the worthalook line below must
# survive, or the mutation is a blunt deletion and not the defect.
if ! grep -qF -- 'obs --label "frozen-ledger-delta-detector (24SPILL-P21 meta-tripwire)"' "${f}"; then
  echo "mutant g10-delete-finding-routing: the deletion took the frozen-ledger neighbour with it — the mutation is not the defect" >&2
  exit 1
fi
if ! grep -qF -- 'obs --label "worthalook-pull-only"' "${f}"; then
  echo "mutant g10-delete-finding-routing: the deletion took a following observation with it — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: the 24LEDGER-P1 finding-routing integrity gate is no longer observed per round"
