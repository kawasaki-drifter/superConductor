#!/usr/bin/env sh
# MUTANT (G-SHRED-e) — "I COULD NOT LOOK" IS ACCEPTED AS "IT IS GONE".
#
# The observation's error is cleared the moment it is returned, so `Gone`'s answer is read from the bool
# alone. Behaviourally this is `gone, _ := h.Gone()`, written so the switch below still compiles rather
# than cascading into an unused variable — the deletion is of the property, not of the syntax.
#
# THIS MUTANT EXISTS BECAUSE THE BUILDER FOUND THE GATE VACUOUS AGAINST IT (REPORT-24ZERO-P2 §4.2).
# G-SHRED-e's first draft built its half as (gone=false, goneErr=EACCES) — the error alongside a bool that
# already said "still there" — so the survivor was recorded by the `!gone` arm and this mutation left ALL
# SEVEN gates green, 7/7. The gate named for the unobservable half could not observe it. The gate now also
# asserts the (gone=TRUE, goneErr != nil) shape, and this mutant is the certification that the amendment
# does something: it is GREEN against the pre-amendment gate and RED against the one in the tree.
#
# It is not a fixture curiosity. It is 24ZERO-P2 relocated into the observation, and the obvious wiring
# produces it:
#
#     present, err := seal.PersistentKeyPresent(keyID, keyGroup)
#     return !present, err        // PersistentKeyPresent answers (false, err) when it CANNOT TELL
#                                 //   => (true, err): could-not-look arrives as it-is-gone
#
# On a locked data-protection keychain — OSStatus -25308, the state a captured box is in when the operator
# fires zeroize — that is EVERY zeroize on the shipping default, answered 200 {"zeroized":true} over a key
# that is still in the keychain.
#
# G-SHRED-e must go RED.
set -eu

# RE-ANCHORED 2026-07-30 (24STAGE-P5 acceptance, reviewer). Obligation 5 rewrote this line —
# `gone, gerr := h.Gone()` became `gone, gerr := observe(name, h.Gone)`, so an observation that DIES reports
# (false, err) rather than unwinding — and the old anchor stopped applying. The MUTATION is unchanged: the
# observation's error is cleared the moment it is returned. See REPORT-24STAGE-P5-builder.md §4.
perl -0pi -e 's#(\Qgone, gerr := observe(name, h.Gone)\E)#$1\n\t\tgerr = nil // the observation could not be made; take the bool at its word#' \
    core/cryptoshred/cryptoshred.go

# Verify against CODE.
if ! grep -qF 'gerr = nil // the observation could not be made' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-e-observation-error-discarded: mutation did not apply — Gone's error is still load-bearing" >&2
    exit 1
fi
if [ "$(grep -cF 'gone, gerr := observe(name, h.Gone)' core/cryptoshred/cryptoshred.go)" != "1" ]; then
    echo "g-shred-e-observation-error-discarded: the observation call is not singular — the anchor cannot be trusted" >&2
    exit 1
fi

# Over-application: the still-there arm is G-SHRED-a's subject and must survive. If it went too, this
# mutant would red G-SHRED-a as well and certify neither honestly.
if ! grep -qF 'case !gone:' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-e-observation-error-discarded: over-applied — the still-there arm (G-SHRED-a) was disturbed" >&2
    exit 1
fi
# ...and the DESTROY error must still be captured, or this is G-SHRED-b's mutation too.
if ! grep -qF 'derr := attempt(name, "destruction", h.Destroy)' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-e-observation-error-discarded: over-applied — Destroy's error capture (G-SHRED-b) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "g-shred-e-observation-error-discarded: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
