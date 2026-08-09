#!/usr/bin/env sh
# MUTANT (G-CHK-c) — THE BRICK (CONTRACT.md §6 obligation 3, mutant 3 of 3; §2 P2).
#
# THE CHEAPEST GREEN FOR G-CHK-a, WRITTEN OUT. "A sealed mission whose record comes back EMPTY is evidence
# that the record was destroyed — refuse." It is one `if`, it needs no checkpoint reasoning at all, it makes
# G-CHK-a pass, and it refuses the second boot of EVERY appliance between its first provision and its first
# answer. docs/00 §5 gives that operator no terminal to argue with, and docs/00 §3 has the sentence this
# mutation earns: "an unattended appliance that can destroy its own data on a misread signal is a worse
# failure."
#
# It is written here in its MOST DEFENSIBLE form — gated on `carried`, so it only fires on stores this build
# sealed, and reusing the real refusal so the operator still gets a recovery act. That is deliberate: a
# clumsier version would be caught by inspection, and the mutants worth freezing are the ones that survive
# inspection. The 24SPILL-P26 round is the standing proof this failure direction is not hypothetical — a
# fail-closed bought a permanent denial of first provision on this very product, one artefact over.
#
# G-CHK-c must go RED. G-CHK-a/-b/-d must NOT: the attacked mission refuses (in-contract), and both
# non-empty missions still round-trip. ⭐ THE ANTI-VACUITY ARM IS THE ONE THAT MAKES THE OTHER MEAN
# ANYTHING, and this mutant is what proves it is load-bearing rather than decorative.
set -eu

# ⚠️ THE NEWLINE IS OUTSIDE \Q...\E — \Q quotes the backslash too.
perl -0pi -e 's#\t\Qattested, carried := sdb.sealedCheckpoint()\E\n#\tattested, carried := sdb.sealedCheckpoint()\n\tif carried && extent.Count == 0 {\n\t\treturn recordLossRefusal(sealedPath, attested, extent)\n\t}\n#s' \
    services/knowledge/sealed_open.go

# Verify against CODE.
if ! grep -qF 'if carried && extent.Count == 0 {' services/knowledge/sealed_open.go; then
    echo "g-chk-c-an-empty-record-after-a-seal-is-refused: mutation did not apply — an empty record is not being refused" >&2
    exit 1
fi
# Counted, not matched: the real refusal call already appears once in this file, so a bare -qF would have
# reported success over a mutation that never landed (H-r10-1's COUNT COLLISION class). Before: one. After:
# two.
if [ "$(grep -cF 'return recordLossRefusal(sealedPath, attested, extent)' services/knowledge/sealed_open.go)" != "2" ]; then
    echo "g-chk-c-an-empty-record-after-a-seal-is-refused: mutation half-applied — expected two reachable refusal returns after the insertion" >&2
    exit 1
fi

# Over-application. The genuine fix must be found ENTIRELY intact: this mutant ADDS an over-refusal, it does
# not remove the check. If the real comparison had gone, G-CHK-c's red would be indistinguishable from the
# comparison mutants above.
if ! grep -qF 'if carried && attested != extent {' services/knowledge/sealed_open.go; then
    echo "g-chk-c-an-empty-record-after-a-seal-is-refused: over-applied — the genuine comparison was removed; this mutant may only ADD a refusal" >&2
    exit 1
fi
if ! grep -qF 'mark, marked = s.recordMark()' services/knowledge/seal_db.go; then
    echo "g-chk-c-an-empty-record-after-a-seal-is-refused: over-applied — Seal no longer captures the mark" >&2
    exit 1
fi
# ⚠️ REPAIRED r66 (H-r46-1, found by REPORT-24SPILL-P29-builder.md §5). This read
# `grep -qF 'pt, err = encodeSealEnvelope(mark, pt); err != nil {'`; 24SPILL-P27 widened the encoder to
# `encodeSealEnvelope(mark, marked, next, pt)` so the literal stopped matching, and ALL FIVE MUTANTS OF THIS
# UNIT REPORTED ROTTED over a Seal that frames the checkpoint perfectly.
# ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION. The repair measures THE PROPERTY — the
# checkpoint `mark` is among the things Seal hands the envelope encoder — and is deliberately
# ORDER- AND ARITY-INDEPENDENT, so the next parameter this envelope grows cannot rot it again.
if ! perl -0ne 'exit(!(/encodeSealEnvelope\(([^)]*)\)/ && $1 =~ /(?:^|[\s,])mark(?:[\s,]|$)/))' \
        services/knowledge/seal_db.go; then
    echo "g-chk-c-an-empty-record-after-a-seal-is-refused: over-applied — the checkpoint is no longer framed into the sealed plaintext" >&2
    exit 1
fi
if ! grep -qF 'st.adoptRecordMark(extent)' services/knowledge/sealed_open.go; then
    echo "g-chk-c-an-empty-record-after-a-seal-is-refused: over-applied — the headerless-store adoption path was disturbed" >&2
    exit 1
fi
exit 0
