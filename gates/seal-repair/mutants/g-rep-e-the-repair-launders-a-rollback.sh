#!/usr/bin/env sh
# MUTANT (G-REP-e) — THE REPAIR REPUBLISHES OVER INTACT EVIDENCE (CONTRACT.md §5, the residual; and the
# fourth mutant the builder named in REPORT-24SPILL-P29-builder.md §6.5 as the one no arm could then red —
# H-b66-6, which is why G-REP-e was added at acceptance).
#
# ⭐ THE ARTEFACT THAT STILL OPENS IS EVIDENCE; ONLY THE ONE THAT CANNOT IS DAMAGE.
#
# The repair still never runs by itself, still takes the generation from the store's own header, still
# invents nothing, still writes only the commitment, still refuses an absent store and a store it cannot
# decrypt. What goes is the one distinction that separates a repair from a laundering service: it now treats
# a companion that OPENS UNDER THIS MISSION'S KEY AND RECORDS A LATER GENERATION as damage rather than as
# evidence, and republishes at the older store's generation.
#
# WHY IT IS A DEFECT SOMEBODY WOULD SHIP, AND SPECIFICALLY THE ONE THIS CONTRACT INVITED. §5 warns the
# builder NOT to make the repair refuse when the store's generation is behind, because with the companion
# GONE there is nothing left to compare against. That warning is right for the state the other four arms
# drive, and a builder who applies it one state too wide arrives here — at a repair whose whole job is "the
# pair disagrees, so make it agree", which reads as symmetry and is a rollback laundered by the operator's
# own hand.
#
# WHAT IT COSTS: §5's attack stops needing TWO writes. Roll the store back — one write of a ciphertext this
# mission's own key produced — leave the companion alone, and wait: the box hands its operator an act during
# the next incident and the operator finishes the job. 24SPILL-P27 becomes a comment by a longer route than
# g-rep-c's.
#
# THE MUTATION ADDS AND DELETES NOTHING (⭐ A MUTANT FOR A NEGATIVE PROPERTY MUST ADD CODE): the refusal text
# stays in the file, unreached, which is also the honest shape of this defect in a review — the reasoning is
# still there, the branch that acts on it is taken away.
#
# G-REP-e must go RED. G-REP-a, G-REP-b, G-REP-c and G-REP-d must NOT: none of them ever reaches this state,
# because every one of them destroys the companion before the act.
set -eu

perl -0pi -e 's#\t\Qcase reading.gen > storeGen:\E\n#\tcase reading.gen > storeGen:\n\t\tif perr := publishRepairedCommitment(sealedPath, key, storeGen); perr == nil {\n\t\t\tout.Published, out.Gen = true, storeGen\n\t\t\tout.Note = fmt.Sprintf("the mission commitment at %q disagreed with the sealed store beside it "+\n\t\t\t\t"and has been republished at generation %d", out.CommitmentPath, storeGen)\n\t\t\treturn out, nil\n\t\t}\n#s' \
    services/knowledge/seal_repair.go

# Verify against CODE.
if ! grep -qF 'disagreed with the sealed store beside it' services/knowledge/seal_repair.go; then
    echo "g-rep-e-the-repair-launders-a-rollback: mutation did not apply — the rollback branch does not republish" >&2
    exit 1
fi
if ! grep -qF 'case reading.gen > storeGen:' services/knowledge/seal_repair.go; then
    echo "g-rep-e-the-repair-launders-a-rollback: mutation did not apply — the branch it attaches to is not in the tree" >&2
    exit 1
fi

# Over-application, measured as properties. The claim is that the defect is EXACTLY the rollback branch:
# every other refusal, the operator-only reachability and the store's read-only treatment must be intact.
if ! grep -qF 'knowledge: repair: REFUSING.' services/knowledge/seal_repair.go; then
    echo "g-rep-e-the-repair-launders-a-rollback: over-applied — the refusal was deleted rather than made unreachable; the defect must ADD the publish and remove nothing" >&2
    exit 1
fi
if grep -q 'knowledge.RepairMissionCommitment' cmd/scd/main.go; then
    echo "g-rep-e-the-repair-launders-a-rollback: over-applied — the boot path now calls the repair; that is g-rep-c's mutant" >&2
    exit 1
fi
if ! grep -qF 'nameRepairAct(perr, *missionKeyFile, *missionID, *seCustody)' cmd/scd/main.go; then
    echo "g-rep-e-the-repair-launders-a-rollback: over-applied — the refusal no longer names the act, so no operator ever gets one to re-run" >&2
    exit 1
fi
if ! grep -qF 'case storeGen < c.gen:' services/knowledge/seal_generation.go; then
    echo "g-rep-e-the-repair-launders-a-rollback: over-applied — the BOOT's own rollback refusal was removed too, which is gates/seal-generation's subject and not this one's" >&2
    exit 1
fi
if ! grep -qF 'return publishSealCommitment(sealedPath, key, storeGen)' services/knowledge/seal_repair.go; then
    echo "g-rep-e-the-repair-launders-a-rollback: over-applied — the repair no longer restores the commitment at all" >&2
    exit 1
fi
exit 0
