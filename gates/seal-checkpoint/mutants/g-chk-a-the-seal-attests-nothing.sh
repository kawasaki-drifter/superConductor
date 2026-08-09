#!/usr/bin/env sh
# MUTANT (G-CHK-a) — THE CAPTURE IS DELETED (CONTRACT.md §6 obligation 3, mutant 1 of 3).
#
# `encodeSealEnvelope` stops framing the checkpoint and hands back the database image bare, so every Seal
# writes a HEADERLESS plaintext. Nothing else moves: the mark is still maintained by the record's writer,
# Seal still asks for it and still reports its absence, the decrypt still calls decodeSealEnvelope, and
# checkSealedRecord still compares and still refuses whenever a checkpoint arrives.
#
# WHY THIS IS A REAL BUG AND NOT THEATRE, AND IT IS THE UNCOMFORTABLE PART: the product's OWN reading of a
# headerless plaintext is "a store sealed by a build from before this commit — carries no checkpoint, adopt
# the record's own extent" (decodeSealEnvelope, checkSealedRecord). That reading is deliberate and it is
# right, because bricking every existing mission would be CONTRACT.md §2 P2's failure. Its cost is that ANY
# regression which stops the header being written degrades SILENTLY to the pre-fix product: no error, no log
# line, no refusal — the box simply stops checkpointing and goes on serving. A build flag, a refactor of the
# envelope, or a merge that drops one line buys back the whole of 24SPILL-P25 with no symptom at all.
# ⭐ OBSERVE THE DESTRUCTION, NOT THE DISAPPEARANCE — this is the destruction, and G-CHK-a is what observes
# it.
#
# G-CHK-a must go RED. G-CHK-b/-c/-d must NOT: with no checkpoint anywhere, every honest seal/reopen cycle
# behaves exactly as it did before 24SPILL-P25, which is the point.
set -eu

# The whole body of encodeSealEnvelope is replaced by a pass-through. `.*?\n}` stops at the first line-start
# closing brace — every brace INSIDE the function is tab-indented, so this cannot run past the function.
# ⚠️ REPAIRED r66 (H-r46-1). Both the MUTATION and its did-it-apply check spelled the encoder's signature
# out in full; 24SPILL-P27 widened it to `(cp recordCheckpoint, marked bool, gen int64, dbImage []byte)` and
# the mutation silently stopped landing — the worst of the two failure modes, because a mutation that does
# not apply certifies nothing while still being counted. The signature line is now CAPTURED and re-emitted
# rather than retyped, so the encoder may grow any parameter it likes and this still replaces its body.
perl -0pi -e 's#(^func encodeSealEnvelope\([^\n]*\{\n).*?\n\}#${1}\treturn dbImage, nil\n}#sm' \
    services/knowledge/seal_checkpoint.go

# Verify against CODE. The magic prefix is what a checkpoint-carrying plaintext IS; if it is still being
# written, nothing happened.
if grep -qF 'out = append(out, sealEnvelopeMagic...)' services/knowledge/seal_checkpoint.go; then
    echo "g-chk-a-the-seal-attests-nothing: mutation did not apply — the envelope still writes the checkpoint magic" >&2
    exit 1
fi
if ! grep -qE '^func encodeSealEnvelope\(.*\) \(\[\]byte, error\) \{$' services/knowledge/seal_checkpoint.go; then
    echo "g-chk-a-the-seal-attests-nothing: mutation did not apply — the encoder's signature was lost, so this is a compile failure and not a measured defect" >&2
    exit 1
fi
# Exactly one line in the file returns the image bare, and it is the one just installed.
if [ "$(grep -cF 'return dbImage, nil' services/knowledge/seal_checkpoint.go)" != "1" ]; then
    echo "g-chk-a-the-seal-attests-nothing: mutation did not apply cleanly — expected exactly one bare pass-through return" >&2
    exit 1
fi

# Over-application. Every OTHER half of the fix must survive, or this mutant's red says nothing about the
# capture specifically.
if ! grep -qF 'mark, marked = s.recordMark()' services/knowledge/seal_db.go; then
    echo "g-chk-a-the-seal-attests-nothing: over-applied — Seal no longer reads the in-memory mark; this mutant deletes the FRAMING, not the mark" >&2
    exit 1
fi
if ! grep -qF 'return recordLossRefusal(sealedPath, attested, extent)' services/knowledge/sealed_open.go; then
    echo "g-chk-a-the-seal-attests-nothing: over-applied — the comparison at the reopen was disturbed" >&2
    exit 1
fi
# The DECODER must be intact: the mutant's claim is that a reader which would happily accept a checkpoint is
# never given one. If the decoder had gone too, the red would be ambiguous between the two halves.
# The DECODER must be intact. Measured as the property it names — it still returns the checkpoint, whether
# the frame it reads carries it and the image beneath it — and not as a retyped return list, which is the
# spelling that rotted here.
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
