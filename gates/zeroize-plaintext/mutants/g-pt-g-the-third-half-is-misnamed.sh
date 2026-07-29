#!/usr/bin/env sh
# MUTANT (G-PT-g) — THE HALF THE OPERATOR READS IN THE 500 BODY IS RENAMED.
#
# "working plaintext" becomes "plaintext". Nothing else changes: the destruction, the observation and the
# composition all behave identically, and the box is exactly as secure as before. What changes is the only
# sentence an operator gets at the confirm boundary when this half survives.
#
# THE NAME IS THE PRODUCT SURFACE, NOT A LABEL. cryptoshred's refusal names the halves that survived, and
# the three halves mean opposite things: a surviving SE wrapping key or wrapped-DEK blob is a mission that
# is still WRAPPED — bad, recoverable-in-principle, no one can read it today. A surviving WORKING
# PLAINTEXT is a mission that is READABLE RIGHT NOW, in the clear, on a mounted volume, on a box the
# operator is about to lose. The contract freezes the string verbatim (§3) for that reason, and
# gates/zeroize-shred's G-SHRED-d gates the same property one layer up, where a survivor recorded under
# the wrong half's name sends someone hunting for a key that is genuinely gone.
#
# The rename is the ordinary shape of this: a tidy-up during a refactor, a "the package is called
# plaintext already" argument, a translation pass. Nothing in Go's type system, and nothing in the eight
# other gates, notices.
#
# G-PT-g must go RED.
set -eu

perl -0pi -e 's#\QName:    "working plaintext",\E#Name:    "plaintext", // MUTANT g-pt-g: the operator-facing name is not the frozen one#' \
    services/knowledge/sealed_open.go

# Verify against CODE.
if grep -qF 'Name:    "working plaintext",' services/knowledge/sealed_open.go; then
    echo "g-pt-g-the-third-half-is-misnamed: mutation did not apply — the half still carries its frozen name" >&2
    exit 1
fi
if ! grep -qF 'MUTANT g-pt-g: the operator-facing name' services/knowledge/sealed_open.go; then
    echo "g-pt-g-the-third-half-is-misnamed: mutation did not apply — the marker is absent" >&2
    exit 1
fi

# Over-application: the half must still be WIRED, or this reds for "not wired" instead of "misnamed" —
# a right-verdict-wrong-reason RED, which is not evidence (docs/03 §3).
if ! grep -qF 'Destroy: s.Zeroize,' services/knowledge/sealed_open.go; then
    echo "g-pt-g-the-third-half-is-misnamed: over-applied — the half's Destroy was disturbed" >&2
    exit 1
fi
if ! grep -qF 'Gone: func() (bool, error) {' services/knowledge/sealed_open.go; then
    echo "g-pt-g-the-third-half-is-misnamed: over-applied — the half's Gone was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-g-the-third-half-is-misnamed: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0
