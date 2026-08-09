#!/usr/bin/env sh
# MUTANT (G-GEN-a, G-GEN-e) — THE COMPARISON IS DELETED (CONTRACT.md §6 obligation 4, mutant 2 of 3).
#
# ⭐ A VERDICT COMPUTED IS NOT A VERDICT PUBLISHED (24REC-P4, 24OPLOG-P1).
#
# Everything this round built survives. The generation is still minted once per seal, still advanced, still
# written into BOTH artefacts, still decoded from the store's header at every reopen, still ADOPTED as the
# value the mission continues from — and the commitment beside the store is still READ, so a foreign or
# unreadable one is still refused (24SPILL-P24's arm is untouched). The only thing that goes is the three
# lines that put the two values side by side.
#
# THIS IS THE PLAUSIBLE HALF OF A TWO-COMMIT FIX: "mint the generation and write it to both artefacts" lands,
# "compare them" is left for the follow-up. A reviewer reading that diff sees a generation threaded end to
# end through five functions, and gates/record-wiring was GREEN over a FALSE property for exactly this
# reason. It is also what 24SPILL-P27 ITSELF was: every statement in encodeSealEnvelope and
# checkSealedRecord was individually correct and no code compared the artefact against anything outside it.
#
# G-GEN-a must go RED (the library reopen serves gen1 silently again) and G-GEN-e must go RED WITH IT (the
# box boots and serves the rolled-back mission — the exact `SERVED at 127.0.0.1:57094` the prover measured).
# Both are named because both genuinely fall: the delivery arm exists to catch a refusal that is computed
# and not delivered, and a deleted comparison is the case where there is nothing to deliver.
#
# G-GEN-b/-c/-d must NOT go red: with no comparison there is nothing to refuse, so every honest mission and
# every restore round-trips.
set -eu

# ⚠️ NEWLINES AND TABS LIVE OUTSIDE \Q...\E — \Q quotes the backslash too, and a multi-line pattern that
# forgets it matches nothing at all.
perl -0pi -e 's#\t\t\Qif gerr := checkSealGeneration(sealedPath, gen, reading); gerr != nil {\E\n\t\t\t\Qreturn nil, gerr\E\n\t\t\Q}\E\n##s' \
    services/knowledge/seal_db.go

# `reading` is now unused and Go will not compile an unused variable, so the read stays and its RESULT is
# discarded. That is the honest shape of this defect: the commitment is still opened, still authenticated,
# still refused if it is foreign — and never compared.
perl -0pi -e 's#\t\t\Qreading, rerr := readSealCommitment(sealedPath, key)\E\n#\t\t_, rerr := readSealCommitment(sealedPath, key)\n#s' \
    services/knowledge/seal_db.go

# Verify against CODE.
if grep -qF 'checkSealGeneration(sealedPath, gen, reading)' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-comparison-is-deleted: mutation did not apply — the reopen still compares the store's generation against the commitment's" >&2
    exit 1
fi
if grep -qF 'reading, rerr := readSealCommitment(sealedPath, key)' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-comparison-is-deleted: mutation did not apply — the commitment's reading is still bound to a name" >&2
    exit 1
fi

# Over-application, measured as properties. The claim is that the defect is EXACTLY the missing comparison:
# the mint, the advance, both writes, the decode, the adoption and the commitment READ must all be found
# intact, or this mutant is one of the others wearing this one's name.
if ! grep -qF 'next := s.generation + 1' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-comparison-is-deleted: over-applied — the generation no longer advances at Seal" >&2
    exit 1
fi
if ! grep -qF 'encodeSealEnvelope(mark, marked, next, pt)' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-comparison-is-deleted: over-applied — the generation is no longer written into the sealed store's header" >&2
    exit 1
fi
if ! grep -qF 'publishSealCommitment(s.sealedPath, s.key, next)' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-comparison-is-deleted: over-applied — the generation is no longer written into the commitment beside the store" >&2
    exit 1
fi
if ! grep -qF 'readSealCommitment(sealedPath, key)' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-comparison-is-deleted: over-applied — the reopen no longer reads the commitment at all; it must still be READ and validated, only never compared" >&2
    exit 1
fi
if ! grep -qF 's.generation = gen' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-comparison-is-deleted: over-applied — the store's own generation is no longer adopted at the open" >&2
    exit 1
fi
if ! grep -qF 'func checkSealGeneration(' services/knowledge/seal_generation.go; then
    echo "g-gen-a-the-comparison-is-deleted: over-applied — the decision function itself was removed; the defect is that nobody CALLS it" >&2
    exit 1
fi
if ! grep -qF 'case storeGen < c.gen:' services/knowledge/seal_generation.go; then
    echo "g-gen-a-the-comparison-is-deleted: over-applied — the rollback row of the state matrix was removed too" >&2
    exit 1
fi
exit 0
