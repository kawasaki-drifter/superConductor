#!/usr/bin/env sh
# MUTANT — G0.12: the FROZEN-LEDGER DELTA DETECTOR observation is DELETED from the `tripwire` recipe.
#
# This is OPEN-FINDINGS 24TRIP-P16 reproduced exactly, and the finding's own history is the mutation: for 33
# commits the recipe made NO observation of TestA03Ledger_TheStandingSetIsFrozen — the 24SPILL-P21 meta-tripwire
# that reds when a tracked export silently loses its only production caller (the seal wiring, the injection
# guard). `just gates` runs the whole antipattern package, which is permanently FAIL by design, so the delta
# is camouflaged behind the baseline red; `just tripwire` selected "every one but A03" and dropped it. So a
# caller-removal delta reds the ledger while every routine run stays GREEN. r117 added the dedicated `obs`
# line; this mutant removes it again, the way a person deletes an observation they think `just gates` already
# covers — and G0.12 must red, because after the deletion the round observes the detector by nothing.
#
# FAITHFUL, NOT ADJACENT. The whole observation goes (the exact three physical lines). A corruption of the
# line instead would be judged by G0.7 (which reads the lines that are PRESENT) and would prove nothing about
# whether the detector is CARRIED. Removing the carrier is precisely the property G0.12 owns.
#
# WHY G0.12 AND NOT G0.10. G0.10 (membership) ALSO reds under this deletion, because the line is declared in
# declaredIndex and now unobserved — that is correct and is the two mechanisms agreeing. But the gate this
# mutant CERTIFIES is G0.12: the requirement that the delta detector be a per-round tripwire at all. Its
# `.gate` names TestG12 and that is the RED this runner asserts.
#
# Anchors go through the ENVIRONMENT, not shell interpolation into the perl program, so perl cannot expand
# `${…}`-shaped text out of the anchor before it is a pattern (measured on g07-observer-accepts-a-shortfall).
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

observation='    obs --label "frozen-ledger-delta-detector (24SPILL-P21 meta-tripwire)" --want 1 \
        --run '"'"'TestA03Ledger_TheStandingSetIsFrozen'"'"' --pkg ./gates/antipattern/ \
        --teeth '"'"'a03ledger-a-new-zero-caller-export'"'"'
'

if ! grep -qF -- 'obs --label "frozen-ledger-delta-detector (24SPILL-P21 meta-tripwire)" --want 1' "${f}"; then
  echo "mutant g12-delete-frozen-ledger: the frozen-ledger observation was not found in ${f} — the mutant misread the recipe" >&2
  exit 1
fi

A="${observation}" perl -0pi -e 's|\Q$ENV{A}\E||' "${f}"

# Verify against the file's BYTES. A mutant that mutates nothing and reports success is docs/04 #3, and one
# of the first ten mutants written here did exactly that.
if grep -qF -- 'frozen-ledger-delta-detector' "${f}"; then
  echo "mutant g12-delete-frozen-ledger: the observation is STILL in the recipe — nothing was mutated" >&2
  exit 1
fi
# It must take ONLY that observation — the A04 neighbour above and the worthalook line below must survive, or
# the mutation is a blunt deletion and not the defect.
if ! grep -qF -- 'obs --label "no-fake-controls (A04)"' "${f}"; then
  echo "mutant g12-delete-frozen-ledger: the deletion took the A04 neighbour with it — the mutation is not the defect" >&2
  exit 1
fi
if ! grep -qF -- 'obs --label "worthalook-pull-only"' "${f}"; then
  echo "mutant g12-delete-frozen-ledger: the deletion took a following observation with it — the mutation is not the defect" >&2
  exit 1
fi
echo "mutant applied: the 24SPILL-P21 frozen-ledger delta detector is no longer observed per round"
