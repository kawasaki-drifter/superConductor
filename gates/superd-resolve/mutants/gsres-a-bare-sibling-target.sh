#!/usr/bin/env sh
# MUTANT (G-SRES-a) — THE defect this unit was created by: the derived target is the BARE sibling
# <bundle>/Contents/MacOS/scd instead of the NESTED scd.app's main executable. That is row 109's original
# shape and the AMFI casualty (REPORT-BUNDLE-SKELETON.md §5 Finding A, proven on the box 2026-07-28): a
# bare nested Mach-O carrying the keychain entitlement is SIGKILLed at exec, so this ships a supervisor
# whose child dies on EVERY spawn — supervision that looks alive and delivers nothing.
#
# It is the most ordinary thing to write: the sibling is right there next to superd, one Join shorter,
# and it "works" in every test that does not actually exec the child.
#
# G-SRES-a must go RED: the bare-sibling DECOY records itself (spawned decoy) and the nested target stays
# cold. Both halves of the gate fire — the nested-never-ran check AND assertDecoysCold.
set -eu

perl -0pi -e 's#\Qfilepath.Join(macOS, "scd.app", "Contents", "MacOS", "scd")\E#filepath.Join(macOS, "scd")#' \
    core/bundlepath/bundlepath.go

# Verify against CODE (not the comment above it — the comment naming scd.app is left in place ON PURPOSE,
# so a check that read the comment would report success over an unmutated resolver: docs/04 #5).
if grep -qF 'filepath.Join(macOS, "scd.app", "Contents", "MacOS", "scd")' core/bundlepath/bundlepath.go; then
    echo "gsres-a-bare-sibling-target: mutation did not apply — the nested scd.app Join is still present" >&2
    exit 1
fi
if ! grep -qF 'target := filepath.Join(macOS, "scd")' core/bundlepath/bundlepath.go; then
    echo "gsres-a-bare-sibling-target: mutation did not apply — no bare-sibling target Join found" >&2
    exit 1
fi
exit 0
