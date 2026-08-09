#!/usr/bin/env sh
# MUTANT (G-REP-b) — THE WAY BACK EXISTS ONLY FOR THE ARTEFACT THAT IS GONE.
#
# ⭐ A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS.
#
# The finding was measured on TWO routes and CONTRACT.md §4 gates both for that reason: `rm` the 106-byte
# companion, or write 96 random bytes over it. The second removes nothing at all and needs no unlink
# permission. This mutant keeps the repair, keeps the act, keeps the delivery — and marks only the ABSENT
# case as having a way back. The corrupted case refuses exactly as it did before this round, names no act,
# and the mission is denied permanently by a write that did not even delete a file.
#
# WHY IT IS A DEFECT SOMEBODY WOULD SHIP, AND NOT THEATRE. The two states are handled in two different
# functions, one file apart: the absent companion is a row of checkSealGeneration's matrix, the unreadable
# one is an early return at OpenSealedDB's call site. A fix authored against the finding's headline — "one
# `rm` of the companion" — lands the first and not the second, and every arm that varies only ABSENCE stays
# green over it. That is exactly why the contract runs both arms and says so in §4.
#
# G-REP-b must go RED. G-REP-a, G-REP-c, G-REP-d and G-REP-e must NOT: the absent-companion route is
# untouched, nothing new serves, and no extra act is offered anywhere.
set -eu

# ⚠️ INSIDE \Q...\E PERL QUOTES THE BACKSLASH TOO, so the Go source's own `\n` escape is written here as a
# single backslash: `\\n` would match TWO backslashes and the mutation would silently not apply. The
# REPLACEMENT half is not \Q-ed and does need `\\n` to emit one backslash. (This cost one apply cycle.)
perl -0pi -e 's#\t\t\t\Qreturn nil, repairable(fmt.Errorf("%w\n%s", rerr, generationRecoveryRoute(sealedPath)),\E\n\t\t\t\t\QsealedPath, gen)\E\n#\t\t\treturn nil, fmt.Errorf("%w\\n%s", rerr, generationRecoveryRoute(sealedPath))\n#s' \
    services/knowledge/seal_db.go

# Verify against CODE.
if grep -qF 'return nil, repairable(fmt.Errorf("%w\n%s", rerr, generationRecoveryRoute(sealedPath)),' services/knowledge/seal_db.go; then
    echo "g-rep-b-only-an-absent-companion-has-a-way-back: mutation did not apply — an unreadable commitment is still marked as having a way back" >&2
    exit 1
fi
if ! grep -qF 'return nil, fmt.Errorf("%w\n%s", rerr, generationRecoveryRoute(sealedPath))' services/knowledge/seal_db.go; then
    echo "g-rep-b-only-an-absent-companion-has-a-way-back: mutation did not apply — the unmarked refusal is not in the tree" >&2
    exit 1
fi

# Over-application, measured as properties. The ABSENT route must be found completely intact — that is the
# whole claim: one of two routes into one state was fixed.
if ! grep -qF 'return repairable(generationRefusal(sealedPath, storeGen, "the mission commitment beside it is GONE",' services/knowledge/seal_generation.go; then
    echo "g-rep-b-only-an-absent-companion-has-a-way-back: over-applied — the ABSENT companion no longer has a way back either, so this is not the one-route defect it claims to be" >&2
    exit 1
fi
if ! grep -qF 'nameRepairAct(perr, *missionKeyFile, *missionID, *seCustody)' cmd/scd/main.go; then
    echo "g-rep-b-only-an-absent-companion-has-a-way-back: over-applied — the refusal no longer names any act at all" >&2
    exit 1
fi
if ! grep -q 'func RepairMissionCommitment(' services/knowledge/seal_repair.go; then
    echo "g-rep-b-only-an-absent-companion-has-a-way-back: over-applied — the repair itself was removed" >&2
    exit 1
fi
if ! grep -qF 'case crerr != nil:' services/knowledge/seal_repair.go; then
    echo "g-rep-b-only-an-absent-companion-has-a-way-back: over-applied — the repair can no longer republish over an unreadable commitment; the defect is that nobody REACHES that branch, not that it is gone" >&2
    exit 1
fi
if ! grep -q 'readSealCommitment(sealedPath, key)' services/knowledge/seal_db.go; then
    echo "g-rep-b-only-an-absent-companion-has-a-way-back: over-applied — the commitment is no longer read at the reopen, so the refusal itself is gone" >&2
    exit 1
fi
exit 0
