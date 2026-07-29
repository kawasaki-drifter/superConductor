#!/usr/bin/env sh
# MUTANT (G-PT-b) — THE APPLIANCE THAT CAN NEVER COMPLETE A ZEROIZE.
#
# `shredFile`'s verdict has three outcomes: the entry is gone (nil), the entry cannot be examined (refuse,
# cause joined), the entry is still there (refuse). This deletes the FIRST — so an absence, which is the
# outcome the whole function exists to produce, falls through to "it cannot be confirmed gone".
#
# The slip is one line and it is entirely ordinary: `os.Lstat` returning an error reads as a problem, and
# forgetting that fs.ErrNotExist is the SUCCESS signal is the same mistake this codebase already makes in
# both directions (`os.IsNotExist` arms appear four times in this file alone). Nothing about the mutated
# code looks wrong — the refusal message is honest, the causes are joined, the type says it can fail.
#
# What it costs is everything: every clean shred refuses, so Scrub refuses, so Zeroize refuses, so
# cryptoshred records the working plaintext as a survivor on a mission that was destroyed perfectly, and
# /v1/operator/zeroize answers 500 to every operator who ever fires it. An operator who cannot destroy a
# box they are about to lose has the WORST version of 24ZERO-P3, not a cautious one — which is why the
# anti-vacuity half is not a formality (gates/zeroize-plaintext/CONTRACT.md §3, rows 2 and 6).
#
# G-PT-b must go RED.
set -eu

perl -0pi -e 's#\Qif errors.Is(serr, fs.ErrNotExist) {\E\n\s*\Qreturn nil // observed absent: whatever the attempts above said, the plaintext is not there\E\n\s*\Q}\E#// MUTANT g-pt-b: absence is no longer the success signal#' \
    services/knowledge/seal_db.go

# Verify against CODE.
if grep -qF 'observed absent: whatever the attempts above said' services/knowledge/seal_db.go; then
    echo "g-pt-b-an-absence-cannot-be-a-success: mutation did not apply — an observed absence is still nil" >&2
    exit 1
fi
if ! grep -qF 'MUTANT g-pt-b: absence is no longer the success signal' services/knowledge/seal_db.go; then
    echo "g-pt-b-an-absence-cannot-be-a-success: mutation did not apply — the marker is absent" >&2
    exit 1
fi

# Over-application, positionally: the STILL-THERE refusal is G-PT-a's subject and must survive, or this
# mutant reds G-PT-a too and certifies neither honestly. So must the observation's own absence arm, which
# is G-PT-f's.
if ! grep -qF 'IS STILL THERE after the shred' services/knowledge/seal_db.go; then
    echo "g-pt-b-an-absence-cannot-be-a-success: over-applied — the still-there refusal (G-PT-a) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if errors.Is(err, fs.ErrNotExist) {' services/knowledge/seal_db.go; then
    echo "g-pt-b-an-absence-cannot-be-a-success: over-applied — the observation's absence arm (G-PT-f) was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-b-an-absence-cannot-be-a-success: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
