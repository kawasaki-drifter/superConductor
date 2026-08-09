#!/usr/bin/env sh
# MUTANT (G-GEN-a) — THE EVIDENCE ADVANCES INSIDE THE ARTEFACT IT CERTIFIES AND NOWHERE ELSE.
#
# ⭐ EVIDENCE THAT TRAVELS INSIDE THE ARTEFACT IT CERTIFIES CANNOT DETECT THE REPLACEMENT OF THAT ARTEFACT.
#
# This is 24SPILL-P27 ITSELF, one round later and with the fix's own vocabulary. The generation is minted,
# it advances, it is written into the sealed store's header, it is decoded and adopted, the commitment is
# published at every seal and the reopen compares the two — and the value published in the COMPANION is
# frozen. So the counter that advances is the one carried by the file the attacker replaces, and the one
# that would order the two moments never moves.
#
# WHY THIS IS THE MUTANT THIS UNIT MOST OWES. CONTRACT.md §3.2 is the one constraint this contract imposes
# on the fix's shape — the evidence must not live only inside the artefact it certifies — and §3.3 requires
# it to ADVANCE. A fix can satisfy the letter of §3.2 (there IS a value in the companion) while satisfying
# neither the letter of §3.3 nor the point of either: the pair is present, the comparison is written, the
# rollback still succeeds. The reopen it produces is not even inconsistent — the rolled-back store carries
# generation 1, the frozen commitment says 1, and the two agree.
#
# It also stays green everywhere it should, which is what makes its red mean the rollback: an untouched
# gen2 store is one generation AHEAD of its frozen commitment, and the state matrix serves S > C on purpose
# (the torn seal — Seal writes the ciphertext, then publishes the commitment). So G-GEN-b/-c keep serving.
#
# G-GEN-a must go RED. G-GEN-b/-c/-d must NOT.
set -eu

perl -0pi -e 's#\t\Qcerr := publishSealCommitment(s.sealedPath, s.key, next)\E\n#\tcerr := publishSealCommitment(s.sealedPath, s.key, 1)\n#s' \
    services/knowledge/seal_db.go

# Verify against CODE.
if grep -qF 'publishSealCommitment(s.sealedPath, s.key, next)' services/knowledge/seal_db.go; then
    echo "g-gen-a-only-the-store-advances: mutation did not apply — the commitment is still published at the advanced generation" >&2
    exit 1
fi
if ! grep -qF 'publishSealCommitment(s.sealedPath, s.key, 1)' services/knowledge/seal_db.go; then
    echo "g-gen-a-only-the-store-advances: mutation did not apply — the frozen publish is not in the tree" >&2
    exit 1
fi

# Over-application, measured as properties. The mint, the advance, the store's own write, the comparison and
# the adoption must all be found intact: the defect is that ONE of the two artefacts stopped advancing.
if ! grep -qF 'next := s.generation + 1' services/knowledge/seal_db.go; then
    echo "g-gen-a-only-the-store-advances: over-applied — the generation no longer advances at all" >&2
    exit 1
fi
if ! grep -qF 'encodeSealEnvelope(mark, marked, next, pt)' services/knowledge/seal_db.go; then
    echo "g-gen-a-only-the-store-advances: over-applied — the sealed store's header no longer carries the advanced generation" >&2
    exit 1
fi
if ! grep -qF 'checkSealGeneration(sealedPath, gen, reading)' services/knowledge/seal_db.go; then
    echo "g-gen-a-only-the-store-advances: over-applied — the reopen no longer compares the two artefacts" >&2
    exit 1
fi
if ! grep -qF 'case storeGen < c.gen:' services/knowledge/seal_generation.go; then
    echo "g-gen-a-only-the-store-advances: over-applied — the rollback row of the state matrix was removed" >&2
    exit 1
fi
if ! grep -qF 's.generation = gen' services/knowledge/seal_db.go; then
    echo "g-gen-a-only-the-store-advances: over-applied — the store's own generation is no longer adopted at the open" >&2
    exit 1
fi
exit 0
