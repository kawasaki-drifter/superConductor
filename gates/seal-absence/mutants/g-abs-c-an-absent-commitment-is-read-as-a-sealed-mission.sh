#!/usr/bin/env sh
# MUTANT (G-ABS-c) — THE BRICK. THE OTHER ANTI-VACUITY HALF.
#
# `missionWasSealedHere` loses its one answer that permits a cold open: the both-halves-absent case — no
# ciphertext, and no record that there ever was any — now answers "a mission was sealed here". Every
# refusal in the fix still fires exactly as designed, G-ABS-a passes, and THE BOX NEVER PROVISIONS AGAIN.
# The first boot of every appliance ever shipped meets `absentStoreRefusal` and stops, and docs/00 §5 is
# "no terminal, ever".
#
# Plausible as shipped code, and it is the specific over-correction this round was closest to freezing:
# REVIEW-r62 §3 records the reviewer almost demanding a REFUSAL at the blob-present/store-absent corner,
# and the finding's own ranked arm (a) is that refusal. The failure is not sloppiness — it is fail-closed
# reasoning applied one step past the evidence, which is why the safe-looking direction needs a mutant as
# much as the unsafe one. docs/00 §3: "an unattended appliance that can destroy its own data on a misread
# signal is a worse failure."
#
# The comment above the mutated line still says "A genuinely new box", and it is LEFT THERE on purpose: a
# self-check that read the comment would report a working first provision over a function that refuses one
# (docs/04 #5 — the antipattern with no mechanical check, which once fooled this project's own verifier).
#
# G-ABS-c must go RED.
set -eu

perl -0pi -e 's#(func missionWasSealedHere.*?)return false, nil#${1}return true, nil#s' \
    services/knowledge/seal_commitment.go

# Verify against CODE: positive evidence of absence is no longer expressible by this function. It has
# exactly one (false, nil) return by construction — that is the property the doc comment claims and the
# only route to a cold open — so counting it is measuring the property, not matching a line.
if [ "$(grep -cF 'return false, nil' services/knowledge/seal_commitment.go)" != "0" ]; then
    echo "g-abs-c-an-absent-commitment-is-read-as-a-sealed-mission: mutation did not apply — missionWasSealedHere can still report positive evidence of absence" >&2
    exit 1
fi
if ! grep -qF 'return true, nil' services/knowledge/seal_commitment.go; then
    echo "g-abs-c-an-absent-commitment-is-read-as-a-sealed-mission: mutation did not apply — the ENOENT branch does not report a sealed mission" >&2
    exit 1
fi

# Over-application, measured as properties.
#
# 1. The consumer must be untouched: the refusal G-ABS-c will now hit has to be the PRODUCT's refusal,
#    reached by the product's own route, not something the mutation introduced.
if ! grep -qF 'return nil, absentStoreRefusal(sealedPath)' services/knowledge/seal_db.go; then
    echo "g-abs-c-an-absent-commitment-is-read-as-a-sealed-mission: over-applied — the absent-store refusal is no longer the thing a first provision meets" >&2
    exit 1
fi
# 2. The three error returns of missionWasSealedHere are other rules (unexaminable entry, unreadable
#    entry, wrong-key/mismatched sentinel) and none of them is this mutant's subject.
# Each fragment is chosen to lie WHOLLY ON ONE SOURCE LINE. The first draft of this check looked for
# "could not be read through", which is split across a Go string concatenation and therefore appears
# nowhere in the file — so a correctly applied mutation was reported as over-applied. A did-it-apply check
# that accuses correct code is worse than none (REPORT-24SEAL-P5 H-2, the builder's, and it was right);
# this one paid for the same lesson a second time, and the fix is to measure against the file, not the
# sentence as it reads in the error message.
for sentence in 'could not be examined' 'demonstrably exists is never an absence' 'does not open under this mission'; do
    if ! grep -qF "${sentence}" services/knowledge/seal_commitment.go; then
        echo "g-abs-c-an-absent-commitment-is-read-as-a-sealed-mission: over-applied — the refusal containing '${sentence}' was disturbed" >&2
        exit 1
    fi
done
# 3. The sentinel comparison must survive: without it the function would answer "sealed" for anything at
#    all and this mutant would be indistinguishable from deleting the read.
if ! grep -qF 'bytes.Equal(pt, []byte(commitmentSentinel))' services/knowledge/seal_commitment.go; then
    echo "g-abs-c-an-absent-commitment-is-read-as-a-sealed-mission: over-applied — the sentinel comparison was disturbed" >&2
    exit 1
fi
exit 0
