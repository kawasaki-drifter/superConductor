#!/usr/bin/env sh
# MUTANT (G-SHRED-c) — THE ANTI-VACUITY HALF. Shred refuses everything, including a shred that worked.
#
# The `len(survivors) == 0 -> nil` early return is deleted, so every call answers a *ShredError — with an
# empty survivor list, which the handler above reads only as "not nil".
#
# Six of the eight gates in this file assert a REFUSAL and every one of them is satisfied by this. That is
# the whole reason G-SHRED-c exists, and the failure it represents is not a safe one: an operator who
# cannot destroy a box they are about to lose has the WORST version of 24ZERO-P2, not the cautious version.
# The endpoint would answer 500 "the mission is still recoverable" over a mission that had just been
# correctly and irreversibly destroyed, and the honest response to that message is to try again — on a box
# whose key is already gone.
#
# It is also the shape a fail-closed over-correction takes: this package was written in response to a
# finding about reporting success too easily, and "always return the error, the caller decides" is one
# careless deletion away.
#
# G-SHRED-c must go RED.
set -eu

perl -0pi -e 's#\Qif len(survivors) == 0 {\E\n\s*\Qreturn nil\E\n\s*\}\n\s*\Qreturn &ShredError{survivors: survivors}\E#return \&ShredError{survivors: survivors}#' \
    core/cryptoshred/cryptoshred.go

# Verify against CODE.
if grep -qF 'if len(survivors) == 0 {' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-c-refuses-every-shred: mutation did not apply — the success return is still guarded" >&2
    exit 1
fi
if [ "$(grep -cF 'return &ShredError{survivors: survivors}' core/cryptoshred/cryptoshred.go)" != "1" ]; then
    echo "g-shred-c-refuses-every-shred: the mutation did not land where it was aimed" >&2
    exit 1
fi

# Over-application: the zero-halves refusal (G-SHRED-g's subject) is a DIFFERENT early return and must
# survive, or this mutant certifies two gates by accident and neither one honestly.
if ! grep -qF 'if len(halves) == 0 {' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-c-refuses-every-shred: over-applied — the zero-halves refusal (G-SHRED-g) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "g-shred-c-refuses-every-shred: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
