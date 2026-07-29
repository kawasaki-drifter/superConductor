#!/usr/bin/env sh
# MUTANT (G-L23p) — THE OBSERVATION OBSERVES NOTHING: a key that is THERE reads ABSENT.
#
# `PersistentKeyPresent` answers `false` for OSStatus 0. The query still runs, the error direction is
# untouched, and the function returns a bool that no longer depends on the keychain.
#
# THIS IS 24ZERO-P2 RESTORED ONE LAYER BELOW ITS OWN FIX, and it is the reason G-L23p exists. The whole
# `core/cryptoshred` composition — every one of `gates/zeroize-shred`'s nine certified mutants — is a rule
# about what to do with an OBSERVATION. Make the observation a constant `false` and the rule is perfectly
# correct over nothing: `Gone` returns `!present` = true for a key that is still in the keychain,
# `cryptoshred.Shred` finds no survivor, `shredEffect` returns nil and `/v1/operator/zeroize` answers
# `200 {"zeroized":true}` while the mission stays fully recoverable under a Secure-Enclave key that never
# died. Every gate in gates/zeroize-shred stays GREEN under it, because none of them can see this function.
#
# Plausible as shipped code: `SecItemCopyMatching`'s success status is `0`, and `0` reads as false in most
# languages and as "no error" in this one. Reading the status the wrong way round here is a one-character
# defect on the confirm boundary, and it fails in the direction where being wrong is unrecoverable.
#
# G-L23p must go RED.
set -eu

perl -0pi -e 's#(\Qswitch st := int(C.l23_persist_present(ctag, cgrp)); st {\E\n\s*\Qcase 0:\E\n\s*)\Qreturn true, nil\E#$1return false, nil#' \
    services/seal/seal_darwin.go

# Verify against CODE. The doc comment above still says the function reports whether the key "still
# EXISTS" and still explains the (false, err) rule at length — left in place ON PURPOSE, because a check
# that read the prose would report success over an observation that no longer observes (docs/04 #5).
if ! perl -0ne 'exit(/\Qswitch st := int(C.l23_persist_present(ctag, cgrp)); st {\E\n\s*case 0:\n\s*return false, nil/ ? 0 : 1)' services/seal/seal_darwin.go; then
    echo "g-l23p-present-key-reads-absent: mutation did not apply — a present key is still reported present" >&2
    exit 1
fi

# Over-application, positionally: the two OTHER arms of the same switch are the absence answer and the
# cannot-tell answer, and this mutant is about neither. If the absence arm went too, the function would be
# a constant in a way that no longer models the defect; if the default arm went, it would be G-SHRED-e's
# subject rather than this one.
if ! grep -qF 'case errSecItemNotFound:' services/seal/seal_darwin.go; then
    echo "g-l23p-present-key-reads-absent: over-applied — the absence arm was disturbed" >&2
    exit 1
fi
if ! grep -qF 'cannot determine whether the persistent key for' services/seal/seal_darwin.go; then
    echo "g-l23p-present-key-reads-absent: over-applied — the cannot-tell arm was disturbed" >&2
    exit 1
fi
# ...and the DELETE query — the destroy half of the same shred, and the thing this gate's transition step
# drives — must be untouched, or the mutant is certifying two properties and neither honestly.
if ! grep -qF 'l23seal: delete persistent key: OSStatus' services/seal/seal_darwin.go; then
    echo "g-l23p-present-key-reads-absent: over-applied — DeletePersistentKey was disturbed" >&2
    exit 1
fi

# And it must COMPILE. A payload that does not build reds its gate at the build step while certifying
# nothing, and that RED is indistinguishable from a real catch in the runner's output (H-runner-1).
if ! buildout=$(go build -tags gate ./services/seal/ 2>&1); then
    echo "g-l23p-present-key-reads-absent: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
