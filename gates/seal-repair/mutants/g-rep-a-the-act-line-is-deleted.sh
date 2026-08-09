#!/usr/bin/env sh
# MUTANT (G-REP-a, G-REP-b) — THE VERDICT IS COMPUTED AND NEVER DELIVERED (CONTRACT.md §6.5, mutant 2 of 3).
#
# ⭐ A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED (24REC-P4, 24OPLOG-P1) — and its sibling:
# ⭐ PROBE THE DELIVERY, NEVER JUST THE CONTENT.
#
# The whole repair survives, works, and is reachable. `RepairMissionCommitment` republishes correctly; the
# `-repair-mission-commitment` flag is registered and dispatched above everything; the refusal still knows
# it has a way back, because `repairable` is still attached at both sites and `RepairableCommitment` still
# answers true. The ONE thing that goes is the call that tells the operator. On a box docs/00 §5 gives no
# terminal and whose L5.6 recovery shell is Track B, a recovery act nobody is told about is a recovery act
# that does not exist — which is 24OPLOG-P1's shape exactly: a message perfected and never delivered.
#
# THIS IS THE PLAUSIBLE HALF OF A TWO-COMMIT FIX. "Build the repair" lands; "print it in the refusal" is
# left for the follow-up, or is lost in a rebase over a Fatalf line that two other units' mutants already
# fight over. A reviewer reading the diff sees a complete, tested, documented recovery entry point.
#
# G-REP-a and G-REP-b must both go RED — the boot refuses and names no act. G-REP-c, G-REP-d and G-REP-e
# must NOT: nothing serves that did not serve, and an act nobody is handed cannot launder anything.
set -eu

perl -0pi -e 's#\t\t\t\QnameRepairAct(perr, *missionKeyFile, *missionID, *seCustody)\E\n##s' cmd/scd/main.go

# Verify against CODE.
if grep -qF 'nameRepairAct(perr,' cmd/scd/main.go; then
    echo "g-rep-a-the-act-line-is-deleted: mutation did not apply — the refusal still names the act" >&2
    exit 1
fi

# Over-application, measured as properties. The claim is that the defect is EXACTLY the missing delivery:
# the repair, its entry point, its marker and the mark on the refusal must all be found intact.
if ! grep -q 'func RepairMissionCommitment(' services/knowledge/seal_repair.go; then
    echo "g-rep-a-the-act-line-is-deleted: over-applied — the repair itself was removed; the defect is that nobody is TOLD about it" >&2
    exit 1
fi
if ! grep -q 'func nameRepairAct(' cmd/scd/repair.go; then
    echo "g-rep-a-the-act-line-is-deleted: over-applied — the composer was removed; the defect is a missing CALL" >&2
    exit 1
fi
if ! grep -q 'os.Exit(runCommitmentRepair(' cmd/scd/main.go; then
    echo "g-rep-a-the-act-line-is-deleted: over-applied — the operator entry point is gone, so the act does not exist to be named" >&2
    exit 1
fi
if ! grep -q 'func RepairableCommitment(' services/knowledge/seal_repair.go; then
    echo "g-rep-a-the-act-line-is-deleted: over-applied — the discriminator that says a refusal HAS a way back was removed" >&2
    exit 1
fi
if ! grep -qF 'SC-REPAIR-ACT:' cmd/scd/repair.go; then
    echo "g-rep-a-the-act-line-is-deleted: over-applied — the marker constant is gone; the line must still be composable, just never emitted" >&2
    exit 1
fi
if ! grep -qF 'log.Fatalf("scd: provision sealed store (mission %q): %v", *missionID, perr)' cmd/scd/main.go; then
    echo "g-rep-a-the-act-line-is-deleted: over-applied — the fail-closed refusal itself was removed" >&2
    exit 1
fi
exit 0
