#!/usr/bin/env sh
# MUTANT (G-REP-c) — THE BOX PERFORMS THE REPAIR ON ITS OWN BEHALF (CONTRACT.md §6.5, mutant 1 of 3; §2 P2
# and §3.4 are the constraints this negates).
#
# ⭐ AUTOMATIC REPUBLICATION IS THE ONE-`rm` BYPASS.
#
# THIS IS THE CHEAPEST GREEN FOR THIS WHOLE UNIT AND THE ONE IT WAS MOST LIKELY TO BUY. Every line the round
# wrote survives: the repair still reads the store, still takes the generation from the store's own header,
# still invents nothing, still refuses the rollback, still writes only the commitment. The only thing that
# changes is WHO DECIDES — the provision refusal calls it and retries instead of handing the operator a
# command. G-REP-a and G-REP-b go GREEN under it (they serve at the boot straight after the act, with every
# mission row intact, and take the "this artefact was not load-bearing" branch), the transcript in the
# builder's REPORT still reads correctly, and a reviewer reading the diff sees a fail-closed that heals
# itself.
#
# WHAT IT COSTS: anybody who can write the run directory plants any ciphertext this mission's key ever
# produced, removes the 106-byte companion, and the box re-mints the missing half on sight and serves it —
# no key, no DEK, no decryption, no SQL, and no operator. That is exactly the state 24SPILL-P27 closed, and
# it is why §2 P2 is a rule about AGENCY: the only mechanism that expresses agency is that nothing on the
# automatic path calls the repair.
#
# G-REP-c must go RED. G-REP-a, G-REP-b, G-REP-d and G-REP-e must NOT.
set -eu

# The repair, at the provision refusal, before the fail-closed. Note that log.Fatalf's line is left BYTE
# IDENTICAL — gates/L2.3 g-l23j-refusal-half-provisions requires it verbatim and gates/seal-absence g-abs-d
# replaces it, so a mutant that rewrote it would be rotting two other units' mutants to make its own point.
perl -0pi -e 's#\t\t\t\QnameRepairAct(perr, *missionKeyFile, *missionID, *seCustody)\E\n#\t\t\tnameRepairAct(perr, *missionKeyFile, *missionID, *seCustody)\n\t\t\tif rep, rok := knowledge.RepairableCommitment(perr); rok {\n\t\t\t\tif dek, kerr := repairMissionDEK(rep.SealedPath, *missionKeyFile, *missionID, *seCustody); kerr == nil {\n\t\t\t\t\t_, rerr := knowledge.RepairMissionCommitment(rep.SealedPath, dek, provisionScratchMB)\n\t\t\t\t\tscrub(dek)\n\t\t\t\t\tif rerr == nil {\n\t\t\t\t\t\tstore, sealed, keyHalves, perr = provisionSealedStore(storePath, *missionKeyFile, *missionID, *seCustody)\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n#s' \
    cmd/scd/main.go

perl -0pi -e 's#\t\t\t\Qlog.Fatalf("scd: provision sealed store (mission %q): %v", *missionID, perr)\E\n#\t\t\tif perr != nil {\n\t\t\t\tlog.Fatalf("scd: provision sealed store (mission %q): %v", *missionID, perr)\n\t\t\t}\n#s' \
    cmd/scd/main.go

# Verify against CODE.
if ! grep -qF 'knowledge.RepairMissionCommitment(rep.SealedPath, dek, provisionScratchMB)' cmd/scd/main.go; then
    echo "g-rep-c-the-repair-runs-by-itself: mutation did not apply — the boot path does not call the repair" >&2
    exit 1
fi
if ! grep -qF 'if perr != nil {' cmd/scd/main.go; then
    echo "g-rep-c-the-repair-runs-by-itself: mutation did not apply — the fail-closed was not made conditional, so the retry can never be reached" >&2
    exit 1
fi

# Over-application, measured as properties, not as an argument list (H-r46-1: it is the self-check that rots).
# The claim is that the defect is EXACTLY who calls the repair. The repair itself, its refusal of the
# rollback, its read-only treatment of the store and the operator entry point must all be found intact.
if ! grep -qF 'log.Fatalf("scd: provision sealed store (mission %q): %v", *missionID, perr)' cmd/scd/main.go; then
    echo "g-rep-c-the-repair-runs-by-itself: over-applied — the fail-closed refusal line is gone; the defect is that the box repairs BEFORE it, not that it stopped refusing" >&2
    exit 1
fi
if ! grep -qF 'nameRepairAct(perr, *missionKeyFile, *missionID, *seCustody)' cmd/scd/main.go; then
    echo "g-rep-c-the-repair-runs-by-itself: over-applied — the refusal no longer names the act; that is a different mutant" >&2
    exit 1
fi
if ! grep -q 'func RepairMissionCommitment(' services/knowledge/seal_repair.go; then
    echo "g-rep-c-the-repair-runs-by-itself: over-applied — the repair itself was removed" >&2
    exit 1
fi
if ! grep -qF 'case reading.gen > storeGen:' services/knowledge/seal_repair.go; then
    echo "g-rep-c-the-repair-runs-by-itself: over-applied — the repair's refusal of a rollback was removed too" >&2
    exit 1
fi
if ! grep -q 'os.Exit(runCommitmentRepair(' cmd/scd/main.go; then
    echo "g-rep-c-the-repair-runs-by-itself: over-applied — the operator's own entry point is gone; the defect ADDS an automatic caller and removes nothing" >&2
    exit 1
fi
exit 0
