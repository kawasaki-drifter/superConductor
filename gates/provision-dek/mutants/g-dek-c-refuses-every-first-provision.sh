#!/usr/bin/env sh
# MUTANT (G-DEK-c) — THE ANTI-VACUITY HALF, AND THE ONE MUTANT HERE THAT IS NOT ABOUT A REFUSAL.
#
# `Inspect` loses the one arm that says yes. Four of this unit's six gates assert a REFUSAL, and every one
# of them is satisfied by a function that refuses everything — a box that provisions nothing, never boots a
# mission again, and passes the exam. That is a loud failure rather than a silent one, but a gate set that
# cannot tell it from a working implementation has stopped observing, and it is the failure direction this
# unit's own contract calls out (a "fix" that refuses whatever it does not understand).
#
# Plausible as shipped code: fail-closed reasoning applied one step too far — "if there is no blob to
# reopen, refuse and let the operator provision explicitly". It is exactly the shape 24SEAL-P5's fix could
# have taken on the loader, and the reason the reviewer wrote a control for it.
#
# G-DEK-c must go RED. If it does not, every refusal gate in this directory is theatre.
set -eu

perl -0pi -e 's#\Qreturn nil, FirstProvision, nil\E#return nil, 0, fmt.Errorf("dekblob: no wrapped-DEK blob at %s — refusing", blobPath)#' \
    core/dekblob/dekblob.go

# Verify against CODE: the only route to FirstProvision is gone. The State constant, its doc comment and
# String() case all remain — a check that grep'd for the identifier would find three of them and report
# success over a function that can no longer return it (docs/04 #3, a name pointing at nothing).
if grep -qF 'return nil, FirstProvision, nil' core/dekblob/dekblob.go; then
    echo "g-dek-c-refuses-every-first-provision: mutation did not apply — Inspect can still return FirstProvision" >&2
    exit 1
fi

# Over-application, positionally: this mutant removes the ACCEPT, and must leave all three refusals — the
# subjects of G-DEK-a, G-DEK-b and the unexaminable-store arm — exactly where they were.
if ! grep -qF 'errBlobUnreadable, blobPath, rerr' core/dekblob/dekblob.go; then
    echo "g-dek-c-refuses-every-first-provision: over-applied — the unreadable-blob refusal was disturbed" >&2
    exit 1
fi
if ! grep -qF 'errMissionLost, storePath, blobPath' core/dekblob/dekblob.go; then
    echo "g-dek-c-refuses-every-first-provision: over-applied — the vanished-blob refusal was disturbed" >&2
    exit 1
fi
exit 0
