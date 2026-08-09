#!/usr/bin/env sh
# MUTANT (G-CHK-d) — THE CHECKPOINT THAT IS MINTED ONCE AND NEVER MAINTAINED (CONTRACT.md §2 P3).
#
# Seal attests the checkpoint this SealedDB was OPENED FROM whenever it has one, and falls back to the
# in-memory mark only on a first provision. Every clause of the fix is still present — capture, framing,
# decode, comparison, refusal — and the value that travels is still one the attacker cannot write. It is
# simply STALE: the mission's record freezes at whatever the first seal saw, and every row written after it
# reads as a tamper on the next boot.
#
# WHY A REAL ENGINEER WRITES THIS. It looks like the conservative choice, and it is even argued in the
# tree's own vocabulary: "the mark this mission continues from is the CHECKED value" (checkSealedRecord's
# own comment). Attesting the value that was CHECKED at the open — rather than one that has moved since —
# reads as the chain-of-custody discipline the fix is built on. The bug is that a high-water mark is not
# custody, it is a WATERLINE, and one that never rises stops being evidence on the second day.
#
# THE FAILURE IT BUYS IS THE OTHER DIRECTION FROM G-CHK-a's, WHICH IS WHY IT NEEDS ITS OWN ARM: the box does
# not read empty, it BRICKS — a normal appliance that answered questions on Monday refuses to boot on
# Tuesday, with a refusal that accuses its own operator of destroying the record. docs/00 §3: "the system
# reports its own truth."
#
# G-CHK-d must go RED. G-CHK-a/-b/-c must NOT: each is a single seal cycle over a store this build first
# provisioned, so the stale branch is never taken.
set -eu

# ⚠️ NEWLINES AND TABS LIVE OUTSIDE \Q...\E — \Q quotes the backslash too.
perl -0pi -e 's#\Qvar mark recordCheckpoint\E\n\t\Qvar marked bool\E\n\t\Qif s.recordMark != nil {\E\n\t\t\Qmark, marked = s.recordMark()\E\n\t\Q}\E#var mark recordCheckpoint\n\tvar marked bool\n\tif s.checkpointCarried {\n\t\tmark, marked = s.checkpoint, true\n\t} else if s.recordMark != nil {\n\t\tmark, marked = s.recordMark()\n\t}#s' \
    services/knowledge/seal_db.go

# Verify against CODE. The stale branch must exist and must come FIRST — a version that reached the memory
# mark anyway would be a no-op reporting success (docs/04 #3, the defect this mechanism exists to catch).
if ! grep -qF 'if s.checkpointCarried {' services/knowledge/seal_db.go; then
    echo "g-chk-d-the-checkpoint-is-minted-once-and-never-maintained: mutation did not apply — Seal does not consult the checkpoint it was opened from" >&2
    exit 1
fi
if ! grep -qF 'mark, marked = s.checkpoint, true' services/knowledge/seal_db.go; then
    echo "g-chk-d-the-checkpoint-is-minted-once-and-never-maintained: mutation did not apply — the stale value is not what gets attested" >&2
    exit 1
fi
if ! grep -qF '} else if s.recordMark != nil {' services/knowledge/seal_db.go; then
    echo "g-chk-d-the-checkpoint-is-minted-once-and-never-maintained: mutation did not apply — the memory mark is not the FALLBACK, so first provision would attest nothing and this would be a different defect" >&2
    exit 1
fi

# Over-application. Every other half of the fix must be intact: this mutant changes WHICH value Seal
# attests and nothing else.
# ⚠️ REPAIRED r66 (H-r46-1, found by REPORT-24SPILL-P29-builder.md §5). This read
# `grep -qF 'pt, err = encodeSealEnvelope(mark, pt); err != nil {'`; 24SPILL-P27 widened the encoder to
# `encodeSealEnvelope(mark, marked, next, pt)` so the literal stopped matching, and ALL FIVE MUTANTS OF THIS
# UNIT REPORTED ROTTED over a Seal that frames the checkpoint perfectly.
# ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION. The repair measures THE PROPERTY — the
# checkpoint `mark` is among the things Seal hands the envelope encoder — and is deliberately
# ORDER- AND ARITY-INDEPENDENT, so the next parameter this envelope grows cannot rot it again.
if ! perl -0ne 'exit(!(/encodeSealEnvelope\(([^)]*)\)/ && $1 =~ /(?:^|[\s,])mark(?:[\s,]|$)/))' \
        services/knowledge/seal_db.go; then
    echo "g-chk-d-the-checkpoint-is-minted-once-and-never-maintained: over-applied — the checkpoint is no longer framed into the sealed plaintext" >&2
    exit 1
fi
if ! grep -qF 'return recordLossRefusal(sealedPath, attested, extent)' services/knowledge/sealed_open.go; then
    echo "g-chk-d-the-checkpoint-is-minted-once-and-never-maintained: over-applied — the comparison at the reopen was disturbed" >&2
    exit 1
fi
if ! grep -qF 's.mark, s.markKnown = recordCheckpoint{Count: nextSeq, Tail: rowHash}, true' services/knowledge/store.go; then
    echo "g-chk-d-the-checkpoint-is-minted-once-and-never-maintained: over-applied — the record writer no longer advances the mark; the mark must still be MAINTAINED and simply not consulted" >&2
    exit 1
fi
if ! grep -qF 'func (s *Store) recordMark() (recordCheckpoint, bool) {' services/knowledge/record_chain.go; then
    echo "g-chk-d-the-checkpoint-is-minted-once-and-never-maintained: over-applied — the mark reader was disturbed" >&2
    exit 1
fi
exit 0
