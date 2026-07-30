#!/usr/bin/env sh
# MUTANT (G-SHRED-f) — THE IDIOMATIC LOOP. The first half that fails ends the shred.
#
# `if err := do(x); err != nil { return err }` inside a range is what a Go programmer writes without
# thinking, it reads as correct at every review, and it is wrong HERE — which is exactly what makes it the
# most likely of these nine to arrive in a real commit.
#
# Two consequences, both bad and both invisible from the call site. (1) The operator asked for the mission
# to be destroyed; a locked keychain is not a reason to leave the wrapped blob sitting on the disk as well.
# Every half that is skipped is a half of the mission that stays recoverable, and on this box the halves
# fail for INDEPENDENT reasons — -25308 from the keychain, EACCES from the filesystem — so one failing
# tells you nothing about the other. (2) The report cannot name every survivor unless every half was
# attempted, so the operator is handed a partial list that reads like a complete one.
#
# G-SHRED-f must go RED.
set -eu

# RE-ANCHORED 2026-07-30 (24STAGE-P5 acceptance, reviewer): obligation 5 made the destruction call
# `attempt(name, "destruction", h.Destroy)`. The MUTATION is unchanged — the first half that fails ends the
# shred — and it is now also the loop that abandons the halves after one that DIED.
perl -0pi -e 's#(\Qderr := attempt(name, "destruction", h.Destroy)\E)#$1\n\t\tif derr != nil {\n\t\t\treturn \&ShredError{survivors: append(survivors, survivor{name: name, cause: derr})}\n\t\t}#' \
    core/cryptoshred/cryptoshred.go

# Verify against CODE.
if ! grep -qF 'return &ShredError{survivors: append(survivors, survivor{name: name, cause: derr})}' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-f-first-failure-short-circuits: mutation did not apply — the loop still attempts every half" >&2
    exit 1
fi

# Over-application: the loop's own arms must be untouched. This mutant is about the halves that never get
# ATTEMPTED, not about how the attempted ones are judged.
if ! grep -qF 'case !gone:' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-f-first-failure-short-circuits: over-applied — the still-there arm (G-SHRED-a) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'case gerr != nil:' core/cryptoshred/cryptoshred.go; then
    echo "g-shred-f-first-failure-short-circuits: over-applied — the unobservable arm (G-SHRED-e) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./core/cryptoshred/ 2>&1); then
    echo "g-shred-f-first-failure-short-circuits: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
