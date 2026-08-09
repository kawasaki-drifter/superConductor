#!/usr/bin/env sh
# MUTANT (G-CHK-a) — THE CAPTURE IS DELETED (CONTRACT.md §6 obligation 3, mutant 1 of 3).
#
# The seal still writes its envelope and still carries its generation; what it stops writing is the ONE
# CLAIM this unit is about — the record checkpoint. Every seal now says "generation N, and I attest nothing
# about the record", which is `NoCheckpoint`, the shape a wiring fault produces and the shape the reopen is
# required to accept. Nothing else moves: the mark is still maintained by the record's writer, Seal still
# asks for it and still reports its absence, the decrypt still calls decodeSealEnvelope, and
# checkSealedRecord still compares and still refuses whenever a checkpoint arrives.
#
# WHY THIS IS A REAL BUG AND NOT THEATRE, AND IT IS THE UNCOMFORTABLE PART: the product's OWN reading of a
# checkpointless envelope is "this seal bound no high-water mark — adopt the record's own extent"
# (decodeSealEnvelope, checkSealedRecord). That reading is deliberate and it is right, because bricking a
# mission over a wiring fault would be CONTRACT.md §2 P2's failure. Its cost is that ANY regression which
# stops the checkpoint being written degrades SILENTLY to the pre-24SPILL-P25 product: no error, no log
# line, no refusal — the box simply stops checkpointing and goes on serving.
# ⭐ OBSERVE THE DESTRUCTION, NOT THE DISAPPEARANCE — this is the destruction, and G-CHK-a is what observes
# it.
#
# ═══ ⚠️ REPAIRED r66, AND THE SECOND HALF OF THE REPAIR IS THE INTERESTING ONE (H-r46-1) ═══
#
# 1. THE MUTATION HAD STOPPED APPLYING. It replaced the whole body of a function it spelled out in full, and
#    24SPILL-P27 widened the signature to `(cp recordCheckpoint, marked bool, gen int64, dbImage []byte)`.
#    That is the failure `--verify-applies` exists for and REPORT-24SPILL-P29-builder.md §5 found it.
#
# 2. AND WHEN IT WAS MADE TO APPLY AGAIN, THE GATE STAYED GREEN — MEASURED, r66. The old mutation returned
#    the DB image bare, so the store carried no envelope at all; post-24SPILL-P27 that also means it carries
#    NO GENERATION, and the reopen then refuses on `checkSealGeneration` (store gen 0 under a commitment at
#    gen 1) before the record is ever compared. The arm saw a refusal, called it a pass, and G-CHK-a was
#    certified by a mechanism that is not its subject.
#    ⭐ WHEN A FIX PUTS A SECOND MECHANISM IN THE SAME FRAME, THE FIRST MECHANISM'S MUTANT STOPS ISOLATING —
#    AND `--verify-applies` CANNOT SEE THAT, BECAUSE THE MUTATION APPLIES PERFECTLY. It is the other half of
#    `H-r46-1` and it is a strictly harder one: the only detector is a DRIVE.
#    So the mutation now deletes the CHECKPOINT CLAIM and leaves the generation travelling beside it. The
#    envelope survives, `Gen: gen` survives, `checkSealGeneration` passes, and the only thing left that can
#    refuse a mission sealed over a dropped record is the checkpoint comparison — which is the property.
#
# G-CHK-a must go RED. G-CHK-b/-c/-d must NOT: with no checkpoint anywhere, every honest seal/reopen cycle
# behaves exactly as it did before 24SPILL-P25, which is the point.
set -eu

perl -0pi -e 's#\t\t\QCount: cp.Count, Tail: cp.Tail, NoCheckpoint: !marked, Gen: gen,\E\n#\t\tCount: 0, Tail: "", NoCheckpoint: true, Gen: gen,\n#s' \
    services/knowledge/seal_checkpoint.go

# Verify against CODE.
if grep -qF 'Count: cp.Count, Tail: cp.Tail, NoCheckpoint: !marked, Gen: gen,' services/knowledge/seal_checkpoint.go; then
    echo "g-chk-a-the-seal-attests-nothing: mutation did not apply — the envelope still carries the record checkpoint" >&2
    exit 1
fi
if ! grep -qF 'Count: 0, Tail: "", NoCheckpoint: true, Gen: gen,' services/knowledge/seal_checkpoint.go; then
    echo "g-chk-a-the-seal-attests-nothing: mutation did not apply — the checkpointless header is not in the tree" >&2
    exit 1
fi

# Over-application. Every OTHER half must survive, or this mutant's red says nothing about the capture
# specifically — and one of these is now load-bearing in a way it was not before r66.
#
# ⭐ THE GENERATION MUST SURVIVE, AND THIS IS THE CHECK THAT KEEPS THIS MUTANT HONEST. If `Gen: gen` went
# with the checkpoint, the store would carry generation 0 under a commitment at generation 1, the reopen
# would refuse on 24SPILL-P27's comparison, and G-CHK-a would go GREEN over a deleted attestation — which
# is exactly what was measured here at r66 and exactly what this repair exists to stop happening again.
if ! grep -qF 'Gen: gen,' services/knowledge/seal_checkpoint.go; then
    echo "g-chk-a-the-seal-attests-nothing: over-applied — the seal no longer writes its GENERATION. 24SPILL-P27's" >&2
    echo "  comparison would then refuse this reopen for its own reason and G-CHK-a would pass over a deleted" >&2
    echo "  attestation. This mutant deletes the CHECKPOINT and nothing else." >&2
    exit 1
fi
# The envelope itself must still be written: this is the deletion of a CLAIM, not of the frame that carries
# it. A headerless plaintext is a different (and, post-24SPILL-P27, a masked) defect.
if ! grep -qF 'out = append(out, sealEnvelopeMagic...)' services/knowledge/seal_checkpoint.go; then
    echo "g-chk-a-the-seal-attests-nothing: over-applied — the envelope is no longer written at all" >&2
    exit 1
fi
if ! grep -qF 'mark, marked = s.recordMark()' services/knowledge/seal_db.go; then
    echo "g-chk-a-the-seal-attests-nothing: over-applied — Seal no longer reads the in-memory mark; this mutant deletes the ATTESTATION, not the mark" >&2
    exit 1
fi
if ! grep -qF 'return recordLossRefusal(sealedPath, attested, extent)' services/knowledge/sealed_open.go; then
    echo "g-chk-a-the-seal-attests-nothing: over-applied — the comparison at the reopen was disturbed" >&2
    exit 1
fi
# The DECODER must be intact: the mutant's claim is that a reader which would happily accept a checkpoint is
# never given one. Measured as the property it names — it still returns the checkpoint, whether the frame it
# reads carries it, and the image beneath it — and not as a retyped return list, which is the spelling that
# rotted here. (Perl resets $1 on the next successful match even when that match has no groups, so the
# capture is bound to a lexical before it is tested three times; that cost one apply cycle at r66.)
if ! perl -0ne 'my $r = /^func decodeSealEnvelope\(pt \[\]byte\) \(([^)]*)\)/m ? $1 : ""; exit(!($r =~ /cp recordCheckpoint/ && $r =~ /carried bool/ && $r =~ /dbImage \[\]byte/))' \
        services/knowledge/seal_checkpoint.go; then
    echo "g-chk-a-the-seal-attests-nothing: over-applied — the decoder was disturbed; only the ENCODER may change" >&2
    exit 1
fi
if ! grep -qF 'if !bytes.HasPrefix(pt, []byte(sealEnvelopeMagic)) {' services/knowledge/seal_checkpoint.go; then
    echo "g-chk-a-the-seal-attests-nothing: over-applied — the decoder's magic discrimination was disturbed" >&2
    exit 1
fi
exit 0
