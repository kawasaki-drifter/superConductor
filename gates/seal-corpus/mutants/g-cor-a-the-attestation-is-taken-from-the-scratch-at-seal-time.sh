#!/usr/bin/env sh
# MUTANT (G-COR-a) — THE ONE CONTRACT.md §3.1 EXISTS TO FORBID, AND IT IS A NO-OP.
#
# ⭐ A CHECKPOINT DERIVED FROM THE ATTACKER'S OWN ARTEFACT IS NOT A CHECKPOINT.
#
# CONTRACT.md §6 obligation 5 names this as the first mutant owed at acceptance: "one that computes the
# attested value from the scratch at seal time (§3.1's direction — the cheapest green, and the failure this
# unit is most likely to buy)". It is the shape the builder said in REPORT §"Contract or gate text I think
# is wrong" it would have reached for first.
#
# It is two lines of Go: at the seal, open the working database you are about to encrypt and measure the
# corpus in it. That satisfies "the seal attests the corpus" in every word — the frame is written, the
# header is carried, the decode splits it off, checkSealedCorpus still compares and still refuses — and it
# attests the attacker's UPDATE, agrees with it at every reopen, and changes NOTHING. This is
# gates/seal-checkpoint's g-chk-a one table over, and it is here for the same reason: the next fix that
# reaches for it is caught by a mechanism instead of by a paragraph.
#
# G-COR-a must go RED. G-COR-c and G-COR-d must NOT: an unattacked mission's working DB at seal time says
# exactly what the promotion said, so every honest path is byte-identical — which is precisely why this
# defect would ship. (G-COR-b goes red too; the same source-of-truth defect covers both attacks, and B has
# its own mutant.)
set -eu

# ⚠️ NEWLINES AND TABS LIVE OUTSIDE \Q...\E — \Q quotes the backslash itself, so `\Qa\n\tb\E` matches a
# literal backslash-n and never the line break (gates/seal-checkpoint's mutants paid for this once).
#
# `context` is not imported by seal_db.go today; measuring a corpus needs one.
perl -0pi -e 's#\Qimport (\E\n\t\Q"crypto/rand"\E#import (\n\t"context"\n\t"crypto/rand"#s' \
    services/knowledge/seal_db.go

# THE SOURCE OF THE ATTESTED VALUE MOVES, AND ONLY THAT: out of this process's memory — where it was
# established at the promotion by the corpus's one in-process writer — and into a fresh read of the file a
# writer on the mission's RAM scratch controls.
perl -0pi -e 's#\Qvar corpus corpusCheckpoint\E\n\t\Qvar corpusMarked bool\E\n\t\Qif s.corpusMark != nil {\E\n\t\t\Qcorpus, corpusMarked = s.corpusMark()\E\n\t\Q}\E#var corpus corpusCheckpoint\n\tvar corpusMarked bool\n\tif wst, oerr := Open(s.workPath); oerr == nil {\n\t\tif ext, eerr := wst.corpusExtent(context.Background()); eerr == nil {\n\t\t\tcorpus, corpusMarked = ext, true\n\t\t}\n\t\t_ = wst.Close()\n\t}#s' \
    services/knowledge/seal_db.go

# Verify against CODE. The memory read is the whole subject: if it is still there, nothing happened.
if grep -qF 'corpus, corpusMarked = s.corpusMark()' services/knowledge/seal_db.go; then
    echo "g-cor-a-the-attestation-is-taken-from-the-scratch-at-seal-time: mutation did not apply — Seal still attests the in-memory corpus mark" >&2
    exit 1
fi
if ! grep -qF 'if ext, eerr := wst.corpusExtent(context.Background()); eerr == nil {' services/knowledge/seal_db.go; then
    echo "g-cor-a-the-attestation-is-taken-from-the-scratch-at-seal-time: mutation did not apply — the corpus is not being measured out of the working DB at the seal" >&2
    exit 1
fi
if ! grep -qF 'if wst, oerr := Open(s.workPath); oerr == nil {' services/knowledge/seal_db.go; then
    echo "g-cor-a-the-attestation-is-taken-from-the-scratch-at-seal-time: mutation did not apply — the working DB is not being opened at the seal" >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. This mutant's claim is that the defect is ENTIRELY in WHERE the
# attested value comes from; every other half of the fix must be found intact, or G-COR-a's red would be a
# different mutant's red arriving under this name.
#
# The promotion must still maintain the mark — it is simply no longer what the seal attests.
if ! grep -qF 'st.adoptCorpusMark(promoted)' services/knowledge/sealed_open.go; then
    echo "g-cor-a-the-attestation-is-taken-from-the-scratch-at-seal-time: over-applied — the promotion no longer advances the corpus mark; this mutant must move only the SOURCE of the attested value" >&2
    exit 1
fi
# The comparison at the reopen must still be made and must still refuse.
if ! grep -qF 'return corpusLossRefusal(sealedPath, attested, found)' services/knowledge/seal_corpus.go; then
    echo "g-cor-a-the-attestation-is-taken-from-the-scratch-at-seal-time: over-applied — the reopen no longer refuses on a disagreement" >&2
    exit 1
fi
# ⚠️ ORDER- AND ARITY-INDEPENDENT, deliberately: ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE
# MUTATION (H-r46-1). The property is that the attested corpus is among the things Seal frames into the
# plaintext, not how many other values travel in that frame.
if ! perl -0ne 'exit(!(/encodeCorpusEnvelope\(([^)]*)\)/ && $1 =~ /(?:^|[\s,])corpus(?:[\s,]|$)/))' \
        services/knowledge/seal_db.go; then
    echo "g-cor-a-the-attestation-is-taken-from-the-scratch-at-seal-time: over-applied — Seal no longer frames the corpus attestation into the plaintext" >&2
    exit 1
fi
if ! perl -0ne 'exit(!(/^\s*([\w, ]+):=\s*decodeCorpusEnvelope\(/m && $1 =~ /(?:^|[\s,])ccp(?:[\s,])/))' \
        services/knowledge/seal_db.go; then
    echo "g-cor-a-the-attestation-is-taken-from-the-scratch-at-seal-time: over-applied — the decrypt no longer splits the corpus attestation off the plaintext" >&2
    exit 1
fi
exit 0
