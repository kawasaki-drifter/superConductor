#!/usr/bin/env sh
# MUTANT (G-GEN-b, G-GEN-d) — THE BRICK (CONTRACT.md §6 obligation 4, mutant 3 of 3; §2 P2).
#
# ⭐ THE CHEAPEST GREEN FOR THE ROLLBACK ARM IS "REFUSE ANYTHING I HAVE NOT SEEN BEFORE", AND IT BRICKS EVERY
# RESTORED APPLIANCE.
#
# One character. The ordering that says "the store is BEHIND its commitment" becomes "the store is not AHEAD
# of its commitment", so a mission whose two artefacts agree — every ordinary reopen, and every coherent
# restore of a backup — is refused as a rollback. The rollback arm goes green and STAYS green; the box that
# is bricked is the honest one.
#
# THIS IS THE FAILURE THIS UNIT IS MOST LIKELY TO BUY and the contract says so in those words. It is also an
# ordinary off-by-one in a comparison whose two sides are both plausible on a first reading — the kind of
# defect that ships because the arm it breaks is the one nobody thinks of as an arm, since it asserts that
# something ordinary still works.
#
# WHAT IT COSTS IN THE FIELD: docs/00 §3 — "an unattended appliance that can destroy its own data on a
# misread signal is a worse failure than capture" — and docs/00 §5 gives the operator no terminal to argue
# with. The mission is intact, valid and decryptable, and the box will not open it again, ever.
#
# G-GEN-b AND G-GEN-d must both go RED, and both are named because both genuinely fall and each is a
# different half of the property: -b is the ordinary reopen this fix must not break, -d is the operator's
# own restore. (G-GEN-c falls with them, for -b's reason — it too is an unrolled-back mission.)
# G-GEN-a must NOT: a fix that refuses everything refuses the rollback too, which is the whole trap.
set -eu

perl -0pi -e 's#\t\Qcase storeGen < c.gen:\E\n#\tcase storeGen <= c.gen:\n#s' services/knowledge/seal_generation.go

# Verify against CODE.
if grep -qF 'case storeGen < c.gen:' services/knowledge/seal_generation.go; then
    echo "g-gen-d-a-store-must-be-strictly-ahead: mutation did not apply — the ordering is still 'behind its commitment'" >&2
    exit 1
fi
if ! grep -qF 'case storeGen <= c.gen:' services/knowledge/seal_generation.go; then
    echo "g-gen-d-a-store-must-be-strictly-ahead: mutation did not apply — the strict-ahead ordering is not in the tree" >&2
    exit 1
fi

# Over-application, measured as properties. Nothing else may move: the mint, the advance, both writes, the
# call and the matrix's other rows must be intact, or the red could be a missing generation rather than a
# refused restore.
if ! grep -qF 'next := s.generation + 1' services/knowledge/seal_db.go; then
    echo "g-gen-d-a-store-must-be-strictly-ahead: over-applied — the generation no longer advances at Seal" >&2
    exit 1
fi
if ! grep -qF 'encodeSealEnvelope(mark, marked, next, pt)' services/knowledge/seal_db.go; then
    echo "g-gen-d-a-store-must-be-strictly-ahead: over-applied — the sealed store's header no longer carries the generation" >&2
    exit 1
fi
if ! grep -qF 'publishSealCommitment(s.sealedPath, s.key, next)' services/knowledge/seal_db.go; then
    echo "g-gen-d-a-store-must-be-strictly-ahead: over-applied — the commitment no longer carries the generation" >&2
    exit 1
fi
if ! grep -qF 'checkSealGeneration(sealedPath, gen, reading)' services/knowledge/seal_db.go; then
    echo "g-gen-d-a-store-must-be-strictly-ahead: over-applied — the reopen no longer calls the decision" >&2
    exit 1
fi
if ! grep -qF 'case !c.present:' services/knowledge/seal_generation.go; then
    echo "g-gen-d-a-store-must-be-strictly-ahead: over-applied — the absent-commitment row of the state matrix was removed" >&2
    exit 1
fi
exit 0
