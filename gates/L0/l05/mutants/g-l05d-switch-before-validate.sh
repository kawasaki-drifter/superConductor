#!/usr/bin/env sh
# MUTANT (G-L05d) — serve-then-validate: the switch is committed BEFORE the health check runs, then
# reverted on failure so the END STATE stays correct.
#
# THE ordering defect (docs/01 §5.7, CONTRACT §L0.5): the health check must GATE the switch — the
# candidate is validated in the INACTIVE slot before promotion. An implementation that switches first
# and only then checks-and-maybe-reverts momentarily serves an UNVALIDATED slot: the appliance briefly
# runs a broken update. Its end state is correct, so a/b/c (pure end-state) all stay GREEN — this is
# exactly why G-L05d samples Active() from INSIDE the health closure. The mutation promotes before
# health() (capturing `old`) and reverts to `old` on failure, faithfully reproducing serve-then-validate
# while keeping every end-state gate green. G-L05d must go RED; a/b/c stay green.
#
# Verified against CODE, explicit if/then.
set -eu

perl -0pi \
  -e 's|\tcandidate := m\.inactive\(\)\n|\tcandidate := m.inactive()\n\told := m.active\n\tm.active = candidate // MUTANT: switch BEFORE health (serve-then-validate)\n|;' \
  -e 's|\tif !health\(\) \{\n|\tif !health() {\n\t\tm.active = old // MUTANT: revert on failure so end-state stays correct (a/b/c blind)\n|;' \
  core/updater/slots.go

# Verify against CODE: BOTH halves of the serve-then-validate mutation must be present.
if ! grep -qF 'm.active = candidate // MUTANT: switch BEFORE health (serve-then-validate)' core/updater/slots.go \
   || ! grep -qF 'm.active = old // MUTANT: revert on failure so end-state stays correct (a/b/c blind)' core/updater/slots.go; then
    echo "g-l05d: serve-then-validate mutation did not fully apply (missing pre-switch or revert)" >&2
    exit 1
fi
exit 0
