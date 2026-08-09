#!/usr/bin/env sh
# MUTANT (G-ABS-a) — THE DISCRIMINATOR DELETED. This is 24SPILL-P24 itself, restored byte-for-byte.
#
# `OpenSealedDB`'s fs.ErrNotExist arm loses the commitment consultation and goes back to what it was
# before this round: "the ciphertext is not there" decided, on its own, that there is no mission here.
# What remains is the stale-plaintext removal and a live *SealedDB — so Open migrates an empty schema,
# InstallAnchorKey mints a fresh genesis anchor and record_keyed marker, and the box attests clean over a
# destroyed audit trail. One unlink, by a writer holding no mission key, no DEK, no SQL access and no
# decryption: `openErr=<nil> rows=0 verifyErr=<nil>` (prover pass 95 §1, reproduced to the byte by this
# arm's own fixture over 57372 bytes of ciphertext).
#
# Plausible as shipped code because it WAS shipped code — for the whole life of the seal, with
# store.go's schema comment discharging 24REC-P3's entire DROP-recursion onto this exact branch. It is
# also the shape a future "simplify the boot path" change reaches for first: the arm looks like a
# not-found fast path and reads as one.
#
# G-ABS-a must go RED.
set -eu

perl -0pi -e 's#\t\tsealedBefore, cerr := missionWasSealedHere\(sealedPath, key\).*?absentStoreRefusal\(sealedPath\)\n\t\t\}\n##s' \
    services/knowledge/seal_db.go

# Verify against CODE, at the SITE. missionWasSealedHere and absentStoreRefusal are both still DECLARED in
# seal_commitment.go, with every sentence of their reasoning intact — deliberately, because a check that
# grep'd either name across the package would find it and report success over a decision that is no longer
# taken anywhere (docs/04 #3, a name pointing at nothing; and #5, a comment believed over code).
if grep -qF 'missionWasSealedHere(sealedPath, key)' services/knowledge/seal_db.go; then
    echo "g-abs-a-absent-store-is-still-a-first-provision: mutation did not apply — the absent-store arm still consults the mission commitment" >&2
    exit 1
fi
if grep -qF 'absentStoreRefusal(sealedPath)' services/knowledge/seal_db.go; then
    echo "g-abs-a-absent-store-is-still-a-first-provision: mutation did not apply — the absent-store refusal is still reachable from the open" >&2
    exit 1
fi

# Over-application, measured as PROPERTIES rather than as line positions (the over-apply self-check is the
# half of a mutant that rots, r46/H-r46-1). Each of these is a distinct thing this mutation must NOT have
# taken with it.
#
# 1. The ARM ITSELF must survive: this mutant removes the commitment decision, not the branch. If the
#    fs.ErrNotExist case were gone, an absent store would take the default arm and REFUSE — the gate would
#    go red for the opposite reason and certify nothing.
if ! grep -qF 'case errors.Is(err, fs.ErrNotExist):' services/knowledge/seal_db.go; then
    echo "g-abs-a-absent-store-is-still-a-first-provision: over-applied — the fs.ErrNotExist arm itself was removed, so an absent store now refuses for the WRONG reason" >&2
    exit 1
fi
# 2. The arm must still reach a cold open: the stale-plaintext removal is its last statement and the
#    function must still fall through to `return s, nil`.
if ! grep -qF '_ = os.Remove(workPath)' services/knowledge/seal_db.go; then
    echo "g-abs-a-absent-store-is-still-a-first-provision: over-applied — the stale-plaintext removal was taken with the mutation" >&2
    exit 1
fi
# 3. The PUBLISH side is a different file and a different arm's subject. If it went too, this mutant would
#    be two defects wearing one name and G-ABS-a's red would not say which.
# ⚠️ REPAIRED r66 (H-r46-1, and it is REPORT-24SPILL-P29-builder.md §5 that found it). This read
# `grep -qF 'publishSealCommitment(s.sealedPath, s.key)'`; 24SPILL-P27 widened the call to
# `(s.sealedPath, s.key, next)` and the trailing `)` made the two-argument literal stop being a substring,
# so this check accused a Seal that publishes perfectly and ALL SIX MUTANTS OF THIS UNIT REPORTED ROTTED.
# ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION — so the repair MEASURES THE PROPERTY (the
# seal path calls the publisher) instead of re-pointing the grep at today's argument list, which would rot
# again at the next parameter.
if ! grep -qE '(^|[^[:alnum:]_])publishSealCommitment\(' services/knowledge/seal_db.go; then
    echo "g-abs-a-absent-store-is-still-a-first-provision: over-applied — Seal no longer publishes the commitment, which is a DIFFERENT mutation" >&2
    exit 1
fi
# 4. The default arm — "I could not read it" is not "it is not there" (24PROV-P4's rule, one artefact over)
#    — must be untouched.
if ! grep -qF 'knowledge: sealed store: %w' services/knowledge/seal_db.go; then
    echo "g-abs-a-absent-store-is-still-a-first-provision: over-applied — the default (unreadable) refusal was disturbed" >&2
    exit 1
fi
exit 0
