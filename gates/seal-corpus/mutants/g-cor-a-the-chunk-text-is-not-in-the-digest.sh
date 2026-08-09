#!/usr/bin/env sh
# MUTANT (G-COR-a) — AN ATTESTATION OF EXTENT THAT IS NOT AN ATTESTATION OF CONTENT.
#
# CONTRACT.md §6 obligation 5 names this as the second mutant owed: "one that attests EXTENT and not CONTENT
# (which G-COR-b keeps green and G-COR-a must catch)". §2 P2 is the whole reason both arms exist — an
# attestation of the row COUNT catches the DELETE and not the EDIT, and an attestation of the TEXT catches
# the EDIT and not the DELETE.
#
# THE FORM IS THE ONE THAT WOULD ACTUALLY SHIP, AND IT IS NOT "DELETE THE DIGEST". It is one column missing
# from a fold of eleven: `text` — the only column in corpus_chunk that IS the ground truth a citation is
# about. Everything else survives. The digest is still computed, still covers the rowid (so 24SPILL-P28's
# index-repointing route stays shut), still covers the provenance and the locators and corpus_chunk_source,
# still refuses a DELETE by both count and digest. A reviewer reading the diff sees ten digestField calls in
# a row and does not count them. ⭐ A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS: the class here is
# "every stored cell that a citation rests on", and the omission of one member is invisible to every arm
# whose attack does not land on that member.
#
# G-COR-a must go RED: the attacker's UPDATE rewrites `text` and nothing else, so the digest is unmoved, the
# count is unmoved, the reopen agrees perfectly and the box hands out a sentence nobody ingested.
# G-COR-b must NOT: a deleted row removes eleven fields and a row delimiter from the fold and drops the
# count, so the extent half catches it — which is exactly the asymmetry §2 P2 asserts, now measured.
set -eu

perl -0pi -e "s#\n\t\tdigestField\(h, 'S', text\)##s" services/knowledge/seal_corpus.go

# Verify against CODE.
if grep -qF "digestField(h, 'S', text)" services/knowledge/seal_corpus.go; then
    echo "g-cor-a-the-chunk-text-is-not-in-the-digest: mutation did not apply — the chunk text is still folded into the digest" >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. Exactly one field leaves the fold; if any of the others went
# with it, G-COR-a's red would be the red of a mutant nobody wrote.
for field in id docID provenance injectionTag locStart locEnd locPage ingestID ingestTime rowID; do
    if ! grep -qF "digestField(h, 'S', ${field})" services/knowledge/seal_corpus.go; then
        echo "g-cor-a-the-chunk-text-is-not-in-the-digest: over-applied — ${field} also left the digest; this mutant removes ONE column" >&2
        exit 1
    fi
done
# The EXTENT half must survive untouched — it is what keeps G-COR-b green and makes this mutant's claim the
# asymmetry it says it is, rather than "the attestation was switched off".
if ! grep -qF 'count++' services/knowledge/seal_corpus.go; then
    echo "g-cor-a-the-chunk-text-is-not-in-the-digest: over-applied — the corpus is no longer counted" >&2
    exit 1
fi
if ! grep -qF 's.digestSourceTable(ctx, h)' services/knowledge/seal_corpus.go; then
    echo "g-cor-a-the-chunk-text-is-not-in-the-digest: over-applied — the locator table left the attestation too" >&2
    exit 1
fi
# The comparison and the refusal are not this mutant's subject.
if ! grep -qF 'return corpusLossRefusal(sealedPath, attested, found)' services/knowledge/seal_corpus.go; then
    echo "g-cor-a-the-chunk-text-is-not-in-the-digest: over-applied — the reopen no longer refuses on a disagreement" >&2
    exit 1
fi
# And the value must still be established at the promotion and attested from memory (§3.1) — this mutant is
# about WHAT is attested, never WHERE the attestation comes from.
if ! grep -qF 'corpus, corpusMarked = s.corpusMark()' services/knowledge/seal_db.go; then
    echo "g-cor-a-the-chunk-text-is-not-in-the-digest: over-applied — the seal no longer attests the in-memory mark" >&2
    exit 1
fi
exit 0
