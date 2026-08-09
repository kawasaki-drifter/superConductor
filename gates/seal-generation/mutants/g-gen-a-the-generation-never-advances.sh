#!/usr/bin/env sh
# MUTANT (G-GEN-a) — THE GENERATION IS MINTED AND NEVER ADVANCES (CONTRACT.md §6 obligation 4, mutant 1 of 3;
# §3.3 "It must ADVANCE" is the constraint this negates).
#
# ⭐ A VALUE THAT IS MERELY DIFFERENT AT EACH SEAL DISTINGUISHES NOTHING — TWO ARTEFACTS THAT DISAGREE
# CANNOT BE ORDERED.
#
# Every seal writes the SAME generation into both artefacts, so the pair always agrees and the comparison
# always passes. Everything else is intact and correct: the value is minted once per seal, it goes into the
# store's header and into the commitment beside it, the reopen decodes both and puts them side by side, and
# every refusal row of the state matrix is still reachable by the routes that do not depend on the counter
# (an absent commitment, a pre-fix commitment).
#
# THIS IS THE FIX THE PRODUCT ALREADY HAD, AND IT IS WHY §3.3 HAD TO SAY SO IN THE CONTRACT. The mission
# commitment before this round was Encrypt(key, commitmentSentinel) under a fresh nonce — a value that
# differs at every seal and orders nothing. A fix that carried "the same marker in both files" and compared
# them for EQUALITY would pass a reviewer's reading, pass the rollback's own intuition ("the two artefacts
# agree, so they are one moment"), and be defeated by the finding's original one `cp`.
#
# G-GEN-a must go RED. G-GEN-b/-c/-d must NOT: an unadvanced generation agrees with itself everywhere, so
# every honest reopen and every restore still serves.
set -eu

perl -0pi -e 's#\t\Qnext := s.generation + 1\E\n#\tnext := int64(1)\n#s' services/knowledge/seal_db.go

# Verify against CODE. (int64(1) and not 1: `next` is an int64 parameter to both writers, and an untyped
# constant through `:=` would be an int and would not compile — a mutation that does not build is a red that
# says nothing about the property.)
if grep -qF 'next := s.generation + 1' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-generation-never-advances: mutation did not apply — the generation still advances at Seal" >&2
    exit 1
fi
if ! grep -qF 'next := int64(1)' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-generation-never-advances: mutation did not apply — the frozen mint is not in the tree" >&2
    exit 1
fi

# Over-application, measured as properties. The claim is that the defect is EXACTLY the missing advance:
# both writes, the comparison, the decode and the adoption must all be found intact.
if ! grep -qF 'encodeSealEnvelope(mark, marked, next, pt)' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-generation-never-advances: over-applied — the generation is no longer written into the sealed store's header" >&2
    exit 1
fi
if ! grep -qF 'publishSealCommitment(s.sealedPath, s.key, next)' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-generation-never-advances: over-applied — the generation is no longer written into the commitment beside the store" >&2
    exit 1
fi
if ! grep -qF 'checkSealGeneration(sealedPath, gen, reading)' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-generation-never-advances: over-applied — the reopen no longer compares the two artefacts; the comparison must SURVIVE and pass" >&2
    exit 1
fi
if ! grep -qF 'case storeGen < c.gen:' services/knowledge/seal_generation.go; then
    echo "g-gen-a-the-generation-never-advances: over-applied — the rollback row of the state matrix was removed" >&2
    exit 1
fi
if ! grep -qF 's.generation = gen' services/knowledge/seal_db.go; then
    echo "g-gen-a-the-generation-never-advances: over-applied — the store's own generation is no longer adopted at the open" >&2
    exit 1
fi
exit 0
