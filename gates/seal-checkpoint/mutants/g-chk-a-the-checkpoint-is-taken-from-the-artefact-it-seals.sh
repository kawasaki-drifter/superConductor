#!/usr/bin/env sh
# MUTANT (G-CHK-a) — THE NAIVE READING OF CONTRACT.md §3.3, WHICH IS A NO-OP.
#
# ⭐ A CHECKPOINT DERIVED FROM THE ATTACKER'S OWN ARTEFACT IS NOT A CHECKPOINT.
#
# §3.3 says the checkpoint must be "captured inside the same Seal that writes the ciphertext". Taken
# literally and no further, that is one line of Go: open the working DB you are about to encrypt and count
# the record. It satisfies the sentence, it is inside Seal, it is captured at the moment of sealing — and it
# records 0 over a dropped record, agrees with the 0 the reopen finds, and greens the gate having changed
# NOTHING. The builder measured this form as a scratch patch before choosing the memory mark
# (REPORT-24SPILL-P25-P26-builder.md §2.1); this mutant is that patch, frozen, so the next fix that reaches
# for it is caught by a mechanism instead of by a paragraph.
#
# THIS IS THE MOST LIKELY WRONG FIX IN THE TREE. It is what a careful reader of the contract writes first.
# Everything else about the unit survives: the envelope is still framed and encrypted, the header is still
# split off at the decrypt, checkSealedRecord still compares and still refuses. Only the SOURCE of the
# attested value moves, from this process's memory to the file a writer on the RAM scratch controls.
#
# G-CHK-a must go RED. G-CHK-b/-c/-d must NOT: an unattacked mission's working DB says 3 and the mark says
# 3, so every honest path is unchanged — which is precisely why this defect would ship.
set -eu

# ⚠️ NEWLINES AND TABS LIVE OUTSIDE \Q...\E. \Q quotes the BACKSLASH too, so `\Qa\n\tb\E` matches a literal
# backslash-n and never the line break it was meant to cross — every multi-line pattern in this directory
# that got that wrong reported FAILED TO APPLY on its first run, which is the only reason the self-checks
# below are worth having.
#
# `context` is not imported by seal_db.go today; the naive form needs it to call recordExtent.
perl -0pi -e 's#\Qimport (\E\n\t\Q"crypto/rand"\E#import (\n\t"context"\n\t"crypto/rand"#s' \
    services/knowledge/seal_db.go

# The capture moves from Store.recordMark (memory, maintained by the record's own writer) to a fresh read of
# the working database — the artefact this Seal is encrypting.
perl -0pi -e 's#\Qvar mark recordCheckpoint\E\n\t\Qvar marked bool\E\n\t\Qif s.recordMark != nil {\E\n\t\t\Qmark, marked = s.recordMark()\E\n\t\Q}\E#var mark recordCheckpoint\n\tvar marked bool\n\tif wst, oerr := Open(s.workPath); oerr == nil {\n\t\tif ext, eerr := wst.recordExtent(context.Background()); eerr == nil {\n\t\t\tmark, marked = ext, true\n\t\t}\n\t\t_ = wst.Close()\n\t}#s' \
    services/knowledge/seal_db.go

# Verify against CODE. The memory read is the whole subject: if it is still there, nothing happened.
if grep -qF 'mark, marked = s.recordMark()' services/knowledge/seal_db.go; then
    echo "g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals: mutation did not apply — Seal still attests the in-memory high-water mark" >&2
    exit 1
fi
if ! grep -qF 'if ext, eerr := wst.recordExtent(context.Background()); eerr == nil {' services/knowledge/seal_db.go; then
    echo "g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals: mutation did not apply — the checkpoint is not being read from the working DB" >&2
    exit 1
fi
if ! grep -qF 'if wst, oerr := Open(s.workPath); oerr == nil {' services/knowledge/seal_db.go; then
    echo "g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals: mutation did not apply — the working DB is not being opened at the seal" >&2
    exit 1
fi

# Over-application, measured as properties. This mutant's claim is that the defect is ENTIRELY in where the
# attested value comes from; every other half of the fix must be found intact, or G-CHK-a's red would be a
# different mutant's red arriving under this name.
# ⚠️ REPAIRED r66 (H-r46-1, found by REPORT-24SPILL-P29-builder.md §5). This read
# `grep -qF 'pt, err = encodeSealEnvelope(mark, pt); err != nil {'`; 24SPILL-P27 widened the encoder to
# `encodeSealEnvelope(mark, marked, next, pt)` so the literal stopped matching, and ALL FIVE MUTANTS OF THIS
# UNIT REPORTED ROTTED over a Seal that frames the checkpoint perfectly.
# ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION. The repair measures THE PROPERTY — the
# checkpoint `mark` is among the things Seal hands the envelope encoder — and is deliberately
# ORDER- AND ARITY-INDEPENDENT, so the next parameter this envelope grows cannot rot it again.
if ! perl -0ne 'exit(!(/encodeSealEnvelope\(([^)]*)\)/ && $1 =~ /(?:^|[\s,])mark(?:[\s,]|$)/))' \
        services/knowledge/seal_db.go; then
    echo "g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals: over-applied — Seal no longer frames the checkpoint into the plaintext" >&2
    exit 1
fi
if ! grep -qF 'return recordLossRefusal(sealedPath, attested, extent)' services/knowledge/sealed_open.go; then
    echo "g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals: over-applied — the comparison at the reopen was disturbed; this mutant must change only the SOURCE of the attested value" >&2
    exit 1
fi
if ! grep -qF 's.mark, s.markKnown = recordCheckpoint{Count: nextSeq, Tail: rowHash}, true' services/knowledge/store.go; then
    echo "g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals: over-applied — the record writer no longer advances the in-memory mark; the mark must still be MAINTAINED, it must simply not be the value the seal attests" >&2
    exit 1
fi
# ⚠️ REPAIRED r66 (H-r46-1). This read `grep -qF 'cp, carried, dbImage, cerr := decodeSealEnvelope(pt)'`;
# 24SPILL-P27 threaded the generation through the same envelope and the reopen now destructures FIVE values.
# The property is that the reopen DECODES THE ENVELOPE and binds the checkpoint out of it — not how many
# other things travel in the same frame — so it is measured that way and cannot rot at the next value.
if ! perl -0ne 'exit(!(/^\s*([\w, ]+):=\s*decodeSealEnvelope\(pt\)/m && $1 =~ /(?:^|[\s,])cp(?:[\s,])/))' \
        services/knowledge/seal_db.go; then
    echo "g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals: over-applied — the decrypt no longer splits the checkpoint off the plaintext" >&2
    exit 1
fi
exit 0
