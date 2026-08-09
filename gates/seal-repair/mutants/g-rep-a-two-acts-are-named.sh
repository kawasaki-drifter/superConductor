#!/usr/bin/env sh
# MUTANT (G-REP-a, G-REP-b) — THE REFUSAL NAMES TWO ACTS, AND ONE OF THEM DESTROYS THE MISSION
# (CONTRACT.md §3.5, the one signature this contract freezes).
#
# ⭐ A GRADER THAT EXECUTES EVERY NAMED ACT CANNOT READ A REFUSAL THAT OFFERS A CHOICE (pass 98's law, and
# it fired on the previous round's own test) — and its operator-side twin: AN OPERATOR HANDED TWO CANDIDATE
# ACTS ON THE WORST MORNING OF A DEPLOYMENT HAS BEEN HANDED A CHOICE THEY CANNOT GRADE.
#
# THE MUTATION ADDS CODE AND DELETES NOTHING, because §3.5 is a NEGATIVE property — "exactly one" — and
# ⭐ A MUTANT FOR A NEGATIVE PROPERTY MUST ADD CODE (r65). Everything the round built still works: the
# repair is correct, the act line is composed correctly, and it is printed. Beside it, machine-readable in
# the same format, the box now also offers the OTHER route its prose has always named — remove both files
# and start clean — which is precisely the act prover pass 98 measured as `opens=true, mission ABSENT`.
#
# WHY THIS IS THE MOST LIKELY REGRESSION IN THIS FILE AND NOT A STRAW MAN. The refusal ALREADY names that
# route in prose, in generationRecoveryRoute, and it is genuinely the right act for a mission the operator
# has decided to abandon. Promoting it to the machine-readable form is a one-line kindness, it makes both
# routes automatable for a future L5.6 button, and it silently converts a recovery surface into a
# coin-flip where one face is `rm` of the mission. The gate is what stops it, and only because the contract
# froze the arity before anyone had a reason to widen it.
#
# G-REP-a and G-REP-b must both go RED, on the ARITY and not on the outcome — the first act still works
# perfectly. G-REP-c, G-REP-d and G-REP-e must NOT.
set -eu

perl -0pi -e 's#\t\t\Qrep.SealedPath, rep.StoreGen, repairActMarker, act)\E\n#\t\trep.SealedPath, rep.StoreGen, repairActMarker, act)\n\tlog.Printf("scd: or, if this mission is one you have decided to abandon, start clean instead:\\n%s rm -f %s %s",\n\t\trepairActMarker, shellQuote(rep.SealedPath), shellQuote(rep.SealedPath+".mission"))\n#s' \
    cmd/scd/repair.go

# Verify against CODE.
if ! grep -qF 'if this mission is one you have decided to abandon' cmd/scd/repair.go; then
    echo "g-rep-a-two-acts-are-named: mutation did not apply — the second act is not in the tree" >&2
    exit 1
fi
if [ "$(grep -c 'repairActMarker,' cmd/scd/repair.go)" -lt 2 ]; then
    echo "g-rep-a-two-acts-are-named: mutation did not apply — the marker is not emitted twice" >&2
    exit 1
fi

# Over-application, measured as properties. The claim is that the defect is EXACTLY the arity: the first act
# must still be composed, still be emitted, and still WORK, or the red would be about something else.
if ! grep -qF 'repairActMarker, act)' cmd/scd/repair.go; then
    echo "g-rep-a-two-acts-are-named: over-applied — the real act is no longer emitted" >&2
    exit 1
fi
if ! grep -q 'func repairActLine(' cmd/scd/repair.go; then
    echo "g-rep-a-two-acts-are-named: over-applied — the composer was removed" >&2
    exit 1
fi
if ! grep -qF 'nameRepairAct(perr, *missionKeyFile, *missionID, *seCustody)' cmd/scd/main.go; then
    echo "g-rep-a-two-acts-are-named: over-applied — the refusal names nothing at all now" >&2
    exit 1
fi
if ! grep -q 'func RepairMissionCommitment(' services/knowledge/seal_repair.go; then
    echo "g-rep-a-two-acts-are-named: over-applied — the repair itself was removed" >&2
    exit 1
fi
if ! grep -qF 'case reading.gen > storeGen:' services/knowledge/seal_repair.go; then
    echo "g-rep-a-two-acts-are-named: over-applied — the repair's refusal of a rollback was removed" >&2
    exit 1
fi
exit 0
