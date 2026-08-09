#!/usr/bin/env sh
# MUTANT (G-REP-a, G-REP-b) — THE REPAIR RE-PROVISIONS INSTEAD OF RESTORING (CONTRACT.md §6.5, mutant 3 of 3;
# §2 P3 and §3.3 are the constraints this negates).
#
# ⭐ A COLD PROVISION OVER A DESTROYED MISSION OPENS PERFECTLY.
#
# THIS IS THE MUTANT THAT DECIDES WHETHER THIS UNIT MEASURES ANYTHING. Under it the box comes back and
# serves — beautifully, immediately, with an address published and every subsequent boot clean. The act
# exits 0 and prints a success sentence. `openErr == nil` is satisfied at every stage, and so is every
# assertion this unit would have made if it had graded a recovery route the way the round before it did:
# prover pass 98 measured `gates/seal-generation`'s own test extracting every act its refusal named,
# `os.RemoveAll`-ing all of them — `act[1]` was `store.db` — and then asserting `openErr == nil`, which THIS
# defect satisfies.
#
# The ONLY thing that can tell is assertMissionIntact: the mission's five authenticated canary rows are
# gone, and the record that attests over them is a fresh empty one. That is 24SPILL-P24's state arrived at
# by a route that calls itself a repair.
#
# IT IS ALSO A DEFECT SOMEBODY WOULD SHIP. "The pair is incoherent, so rebuild the pair" is the obvious
# reading of the state if you have not noticed that one half of it IS the mission; it is one `RemoveAll`
# away from the honest code, and it is the exact act the product's own refusal used to name last.
#
# G-REP-a and G-REP-b must both go RED, and the red must be THE ROWS and not the open. G-REP-c, G-REP-d and
# G-REP-e must NOT: no act is carried out in c or d, and in e the repair refuses before it reaches here.
set -eu

perl -0pi -e 's#\t\Qif storeGen == 0 {\E\n\t\t\Qreturn publishCommitmentPlaintext(sealedPath, key, []byte(commitmentSentinel))\E\n\t\Q}\E\n\t\Qreturn publishSealCommitment(sealedPath, key, storeGen)\E\n#\t_ = os.Remove(sealedPath)\n\t_ = os.Remove(commitmentPathFor(sealedPath))\n\treturn nil\n#s' \
    services/knowledge/seal_repair.go

# `os` is not imported in this file at HEAD — the repair reads through artefact.ReadWhole and writes through
# the seal's own publish, and it touches the filesystem nowhere else. That is itself the property here.
perl -0pi -e 's#\t\Q"io/fs"\E\n#\t"io/fs"\n\t"os"\n#s' services/knowledge/seal_repair.go

# Verify against CODE.
if grep -qF 'return publishSealCommitment(sealedPath, key, storeGen)' services/knowledge/seal_repair.go; then
    echo "g-rep-a-the-repair-reprovisions: mutation did not apply — the repair still restores the commitment" >&2
    exit 1
fi
if ! grep -qF '_ = os.Remove(sealedPath)' services/knowledge/seal_repair.go; then
    echo "g-rep-a-the-repair-reprovisions: mutation did not apply — the repair does not remove the sealed store" >&2
    exit 1
fi

# Over-application, measured as properties. The claim is that the defect is EXACTLY what the repair does at
# the end: it is still reached only by the operator, it still refuses a rollback, and the refusal still names
# it. If any of those went too, this mutant is one of the others wearing this one's name.
if ! grep -qF 'case reading.gen > storeGen:' services/knowledge/seal_repair.go; then
    echo "g-rep-a-the-repair-reprovisions: over-applied — the repair's refusal of a rollback was removed" >&2
    exit 1
fi
if ! grep -qF 'nameRepairAct(perr, *missionKeyFile, *missionID, *seCustody)' cmd/scd/main.go; then
    echo "g-rep-a-the-repair-reprovisions: over-applied — the refusal no longer names the act, so the act is never carried out and the destruction never happens" >&2
    exit 1
fi
if grep -q 'knowledge.RepairMissionCommitment' cmd/scd/main.go; then
    echo "g-rep-a-the-repair-reprovisions: over-applied — the boot path now calls the repair; that is g-rep-c's mutant and it would red a different arm" >&2
    exit 1
fi
if ! grep -q 'os.Exit(runCommitmentRepair(' cmd/scd/main.go; then
    echo "g-rep-a-the-repair-reprovisions: over-applied — the operator entry point is gone" >&2
    exit 1
fi
if ! grep -q 'func publishSealCommitment(' services/knowledge/seal_commitment.go; then
    echo "g-rep-a-the-repair-reprovisions: over-applied — the seal's own publish was removed, so the ordinary seal is broken too and the red would say nothing about the repair" >&2
    exit 1
fi
exit 0
