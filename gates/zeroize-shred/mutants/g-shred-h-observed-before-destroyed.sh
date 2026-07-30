#!/usr/bin/env sh
# MUTANT (G-SHRED-h) — THE OBSERVATION IS TAKEN BEFORE THE DESTRUCTION.
#
# `Gone` is asked first, `Destroy` second. Both still run, every error is still captured, every arm of the
# switch is untouched — and every clean shred is now reported as a partial one, because each half is
# observed while it is still there.
#
# The way it arrives is an optimisation, and a defensible-sounding one: ask first so an already-absent half
# can skip its destroy (idempotency, which this product cares about — DeletePersistentKey tolerates -25300
# and the blob's Destroy tolerates ENOENT for exactly that reason). Reorder the two calls to set that up
# and the meaning of the answer inverts.
#
# What the operator gets is the ANTI-VACUITY failure with the opposite sign to G-SHRED-c's: not "it refuses
# everything" but "it refuses everything that WORKED". The 500 says the mission is still recoverable over a
# mission that has just been irreversibly destroyed, and the honest response to that sentence — try again,
# then go looking for what survived — is spent on a box whose key no longer exists.
#
# G-SHRED-c cannot see it: its fixture answers `true` whenever it is asked, so the order is invisible to
# it. That is not a flaw in G-SHRED-c — the independence of Destroy and Gone is the property IT is making —
# and it is why G-SHRED-h was added at acceptance with a stateful fixture of its own (REPORT-24ZERO-P2
# §4.3, the builder's: it measured the swap leaving all seven original gates `ok`).
#
# G-SHRED-h must go RED.
set -eu

# RE-ANCHORED 2026-07-30 (24STAGE-P5 acceptance, reviewer): obligation 5 rewrote BOTH lines this mutant
# swaps — `attempt(name, "destruction", h.Destroy)` and `observe(name, h.Gone)` — so both anchors rotted at
# once. The MUTATION is unchanged: the observation is taken before the destruction.
perl -0pi -e 's#\Qderr := attempt(name, "destruction", h.Destroy)\E\n(.*?)\Qgone, gerr := observe(name, h.Gone)\E#gone, gerr := observe(name, h.Gone)\n$1derr := attempt(name, "destruction", h.Destroy)#s' \
    core/cryptoshred/cryptoshred.go

# Verify against CODE, and POSITIONALLY: "the observation comes first" is a fact about order, so the check
# has to be about order too. A grep for either call alone passes on the unmutated file.
if ! perl -0ne 'exit(index($_, "gone, gerr := observe(name, h.Gone)") < index($_, "derr := attempt(name, \"destruction\", h.Destroy)") ? 0 : 1)' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-h-observed-before-destroyed: mutation did not apply — Destroy still runs before Gone" >&2
    exit 1
fi

# Over-application: both calls must still be there, exactly once each. A mutation that DELETED one would
# red the gate for a different reason entirely.
if [ "$(grep -cF 'derr := attempt(name, "destruction", h.Destroy)' core/cryptoshred/cryptoshred.go)" != "1" ]; then
    echo "g-shred-h-observed-before-destroyed: over-applied — the Destroy call is not singular" >&2
    exit 1
fi
if [ "$(grep -cF 'gone, gerr := observe(name, h.Gone)' core/cryptoshred/cryptoshred.go)" != "1" ]; then
    echo "g-shred-h-observed-before-destroyed: over-applied — the Gone call is not singular" >&2
    exit 1
fi
# ...and the judgement of what they returned is untouched: this is a mutation of ORDER only.
if ! grep -qF 'case !gone:' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-h-observed-before-destroyed: over-applied — the still-there arm (G-SHRED-a) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'case gerr != nil:' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-h-observed-before-destroyed: over-applied — the unobservable arm (G-SHRED-e) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "g-shred-h-observed-before-destroyed: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
