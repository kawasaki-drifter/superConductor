#!/usr/bin/env sh
# MUTANT (G-REP-d) — THE FIX IS BOUGHT BY BREAKING THE ORDINARY BOOT.
#
# ⭐ A FIX THAT IS PAID FOR BY THE HEALTHY PATH IS NOT A FIX. G-REP-d exists because a red in G-REP-a could
# otherwise be the PBKDF2 derivation, the seeded rows, the anchor key, the seal or the boot harness — and
# because the cheapest way to satisfy an availability finding is to add a branch above everything else in
# main and get its condition wrong.
#
# The dispatch of the operator's repair sits ABOVE the run directory's MkdirAll, the boot sweeps, the
# capability registry and everything that binds, and it EXITS. That placement is right and this mutant does
# not touch it: it inverts the one condition that decides whether this process is a repair or an appliance.
# Every box then runs the repair against an empty path, refuses, and exits 1 — a mission that was never
# damaged, on a box that was never asked to repair anything, denied by the remedy for a defect it does not
# have.
#
# WHY IT IS A DEFECT SOMEBODY WOULD SHIP. It is one character, in a guard that is exercised by no test on
# the healthy side unless a gate insists on booting an UNDAMAGED mission — which is the entire job of the
# arm it reds. A flag whose empty value means "not this mode" is the shape that produces this typo, and
# `cmd/scd` now carries eight of them.
#
# G-REP-d must go RED on its very first boot. (G-REP-a, G-REP-b, G-REP-c and G-REP-e red under it too, at
# their own anti-vacuity SETUP assertions, which is the correct behaviour of arms whose fixture cannot boot;
# only G-REP-d is claimed here, because it is the arm whose SUBJECT is the healthy path.)
set -eu

perl -0pi -e 's#\t\Qif *repairCommitment != "" {\E\n#\tif *repairCommitment == "" {\n#s' cmd/scd/main.go

# Verify against CODE.
if grep -qF 'if *repairCommitment != "" {' cmd/scd/main.go; then
    echo "g-rep-d-the-repair-dispatch-guard-is-inverted: mutation did not apply — the dispatch is still guarded on the flag being SET" >&2
    exit 1
fi
if ! grep -qF 'if *repairCommitment == "" {' cmd/scd/main.go; then
    echo "g-rep-d-the-repair-dispatch-guard-is-inverted: mutation did not apply — the inverted guard is not in the tree" >&2
    exit 1
fi

# Over-application, measured as properties. The claim is that the defect is EXACTLY the guard: the flag, the
# runner, the placement above MkdirAll and the whole repair must be found intact.
if ! grep -q 'os.Exit(runCommitmentRepair(' cmd/scd/main.go; then
    echo "g-rep-d-the-repair-dispatch-guard-is-inverted: over-applied — the dispatch itself was removed" >&2
    exit 1
fi
if ! grep -qF 'flag.String(repairFlagName, ""' cmd/scd/main.go; then
    echo "g-rep-d-the-repair-dispatch-guard-is-inverted: over-applied — the flag is gone" >&2
    exit 1
fi
if ! grep -q 'func RepairMissionCommitment(' services/knowledge/seal_repair.go; then
    echo "g-rep-d-the-repair-dispatch-guard-is-inverted: over-applied — the repair itself was removed" >&2
    exit 1
fi
if ! grep -qF 'nameRepairAct(perr, *missionKeyFile, *missionID, *seCustody)' cmd/scd/main.go; then
    echo "g-rep-d-the-repair-dispatch-guard-is-inverted: over-applied — the refusal no longer names the act" >&2
    exit 1
fi
# THE PLACEMENT IS THE OTHER HALF OF THIS PROPERTY AND IT MUST SURVIVE: the dispatch stays ABOVE the run
# directory's creation, or a repair invocation starts leaving state behind and this mutant is measuring that
# instead. Measured as an ORDER, not as a line number.
if ! perl -0ne 'my $a = index($_, "os.Exit(runCommitmentRepair("); my $b = index($_, "os.MkdirAll(*runDir"); exit(!($a >= 0 && $b >= 0 && $a < $b))' cmd/scd/main.go; then
    echo "g-rep-d-the-repair-dispatch-guard-is-inverted: over-applied — the repair dispatch is no longer above the run directory's MkdirAll" >&2
    exit 1
fi
exit 0
