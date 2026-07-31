#!/usr/bin/env sh
# MUTANT (G-L23p, the ABSENCE arm) — A KEY THAT IS GONE READS PRESENT.
#
# `PersistentKeyPresent` answers `true` for `errSecItemNotFound`. The presence arm is untouched, the
# error direction is untouched, and the one status that is POSITIVE EVIDENCE OF ABSENCE now reports the
# thing it proves is gone as still there.
#
# WHY THIS MUTANT EXISTS, and it is a finding rather than a gap somebody forgot. `OPEN-FINDINGS`
# 24MUT-P11: this gate file holds TWO gates and its only recorded mutant declared the bare family prefix
# `TestG_L23p_`, which selects both. `gate_rc` is the exit code of the PACKAGE for the whole `-run`
# selection, so one failing test and one passing test are indistinguishable from all-failing — the runner
# printed `RED (gate TestG_L23p_ caught it)` and credited BOTH gates. Measured: under
# `g-l23p-present-key-reads-absent`, `TestG_L23p_ANeverMintedTagIsAbsentWithoutError` **PASSES**, which is
# verbatim the runner's own definition of vacuous. And it cannot be otherwise — that mutant flips `case 0:`
# and its own over-application guards ASSERT that `case errSecItemNotFound:` is left standing, which is
# precisely the arm this gate observes. That mutant is well written; it was certifying one gate and being
# credited with two. Its `.gate` is now narrowed to the gate it really reddens, and this is the other one.
#
# WHAT IT COSTS IF IT SHIPS. `cryptoshred.Half.Gone` is `!present`, so a key that really died reads as a
# SURVIVOR: `/v1/operator/zeroize` can never answer `{"zeroized":true}` on a box in PBKDF2 mode, on a box
# whose mission id differs, or on a box whose key died an hour ago — every one of them a 500 naming the
# Secure-Enclave wrapping key. That is the OPPOSITE failure direction from its sibling and it is not the
# harmless one: an operator at the confirm boundary of a machine they are about to lose is told the
# destruction did not happen, so they do it again, and again, and eventually route around the button.
# Fail-closed is the right default and it is only honest if absence is establishable.
#
# Plausible as shipped code: inverting one boolean in the arm that reads `not found`, or reordering the
# two `case`s while keeping the bodies. A one-character defect on the confirm boundary.
#
# G-L23p (the absence gate) must go RED.
set -eu

perl -0pi -e 's#(\Qswitch st := int(C.l23_persist_present(ctag, cgrp)); st {\E\n\s*\Qcase 0:\E\n\s*\Qreturn true, nil\E\n\s*\Qcase errSecItemNotFound:\E\n\s*)\Qreturn false, nil\E#$1return true, nil#' \
    services/seal/seal_darwin.go

# Verify against CODE. The doc comment above the function still explains at length that
# errSecItemNotFound is "the ONE status that is positive evidence of absence" — left in place ON PURPOSE,
# because a check that read the prose would report success over an answer that no longer means it
# (docs/04 #5).
if ! perl -0ne 'exit(/\Qcase errSecItemNotFound:\E\n\s*return true, nil/ ? 0 : 1)' services/seal/seal_darwin.go; then
    echo "g-l23p2-absent-reads-present: mutation did not apply — an absent key is still reported absent" >&2
    exit 1
fi

# Over-application, positionally: the PRESENCE arm is its sibling mutant's subject and must be left
# standing, or this mutant is certifying that gate's property instead of this one and the RED does not
# attribute (docs/04, and REVIEW-F-r13-1's rule — leave the sibling guard standing so the RED attributes).
if ! perl -0ne 'exit(/\Qcase 0:\E\n\s*return true, nil/ ? 0 : 1)' services/seal/seal_darwin.go; then
    echo "g-l23p2-absent-reads-present: over-applied — the PRESENCE arm was disturbed, which is the sibling mutant's subject" >&2
    exit 1
fi
# The cannot-tell arm is G-SHRED-e's subject, not this one.
if ! grep -qF 'cannot determine whether the persistent key for' services/seal/seal_darwin.go; then
    echo "g-l23p2-absent-reads-present: over-applied — the cannot-tell arm was disturbed" >&2
    exit 1
fi
# ...and the DELETE query — the destroy half of the same shred — must be untouched, or the mutant is
# certifying two properties and neither honestly.
if ! grep -qF 'l23seal: delete persistent key: OSStatus' services/seal/seal_darwin.go; then
    echo "g-l23p2-absent-reads-present: over-applied — DeletePersistentKey was disturbed" >&2
    exit 1
fi

# And it must COMPILE. A payload that does not build reds its gate at the build step while certifying
# nothing, and that RED is indistinguishable from a real catch in the runner's output (H-runner-1).
if ! buildout=$(go build -tags gate ./services/seal/ 2>&1); then
    echo "g-l23p2-absent-reads-present: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
