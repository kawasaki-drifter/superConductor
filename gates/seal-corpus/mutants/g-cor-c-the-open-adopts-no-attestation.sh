#!/usr/bin/env sh
# MUTANT (G-COR-c) — THE CHAIN OF CUSTODY IS BROKEN AT EVERY OPEN, AND THE MISSION STILL SERVES.
#
# The attestation is established at the promotion, framed at the seal, split off at the decrypt, measured
# and COMPARED and REFUSED at the reopen — and then not carried forward. What this mutant removes is the one
# line that makes a mission's seal cycles a CHAIN rather than a single link: the adoption of the checked
# value at the open. Every arm of the attack path still fires on the first cycle.
#
# The defect it produces is a mission that attests its corpus ONCE and never again: a box provisioned,
# sealed, and reopened is thereafter carrying no corpus attestation at all, so the two-process scratch write
# this whole unit exists to refuse reopens clean on the second cycle and every cycle after it. THE PRODUCT
# IS NOT SILENT ABOUT IT — Seal reports "NO CORPUS ATTESTATION was made" and joins it into what Close
# returns — and that report is the effect this arm observes, which is the point: a fail-closed mechanism
# whose maintenance stopped must be audible on the honest path, or it is a mechanism nobody will notice is
# gone until the morning it was needed.
#
# G-COR-c must go RED — an untouched mission's ordinary second seal cycle now returns an error from Close.
# ⭐ BOTH HALVES, ALWAYS: G-COR-c is the arm that keeps this unit's refusal from being bought by breaking
# the ordinary corpus, and a mutant that makes an HONEST mission report a fault is the only way to know it
# has teeth. G-COR-d must NOT go red: its second promotion re-establishes the mark on the store it just
# built, so the routine re-provisioning path is unaffected — which is why the defect would survive review.
set -eu

perl -0pi -e 's#\n\t\Qif carried {\E\n\t\t\Qst.adoptCorpusMark(attested)\E\n\t\Q} else {\E\n\t\t\Qst.adoptCorpusMark(found)\E\n\t\Q}\E##s' \
    services/knowledge/seal_corpus.go

# Verify against CODE.
if grep -qF 'st.adoptCorpusMark(attested)' services/knowledge/seal_corpus.go; then
    echo "g-cor-c-the-open-adopts-no-attestation: mutation did not apply — the open still adopts the attested value" >&2
    exit 1
fi
if grep -qF 'st.adoptCorpusMark(found)' services/knowledge/seal_corpus.go; then
    echo "g-cor-c-the-open-adopts-no-attestation: mutation did not apply — the open still adopts the corpus's own extent" >&2
    exit 1
fi

# OVER-APPLICATION, MEASURED AS PROPERTIES. The comparison and its refusal are NOT this mutant's subject:
# the first cycle of every attack must still be caught, or this would be "the corpus check was deleted".
if ! grep -qF 'if carried && attested != found {' services/knowledge/seal_corpus.go; then
    echo "g-cor-c-the-open-adopts-no-attestation: over-applied — the comparison at the reopen went with the adoption" >&2
    exit 1
fi
if ! grep -qF 'return corpusLossRefusal(sealedPath, attested, found)' services/knowledge/seal_corpus.go; then
    echo "g-cor-c-the-open-adopts-no-attestation: over-applied — the refusal is gone" >&2
    exit 1
fi
if ! grep -qF 'found, err := st.corpusExtent(ctx)' services/knowledge/seal_corpus.go; then
    echo "g-cor-c-the-open-adopts-no-attestation: over-applied — the corpus is no longer measured at the reopen" >&2
    exit 1
fi
# The PROMOTION's adoption must survive — it is the other caller of adoptCorpusMark and the reason G-COR-d
# stays green under this mutation.
if ! grep -qF 'st.adoptCorpusMark(promoted)' services/knowledge/sealed_open.go; then
    echo "g-cor-c-the-open-adopts-no-attestation: over-applied — the promotion's adoption went too; this mutant removes only the OPEN's" >&2
    exit 1
fi
# And the seal must still report an unattested corpus, because that report IS the effect this arm observes.
if ! grep -qF 'NO CORPUS ATTESTATION was made' services/knowledge/seal_db.go; then
    echo "g-cor-c-the-open-adopts-no-attestation: over-applied — the seal no longer reports a missing corpus attestation, so this mutant's effect would be silent for a reason it did not create" >&2
    exit 1
fi
exit 0
