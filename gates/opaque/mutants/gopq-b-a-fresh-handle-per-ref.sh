#!/usr/bin/env sh
# MUTANT (G-OPQ-b, clause b1) — THE OVER-CORRECTION: EVERY Ref GETS ITS OWN HANDLE, AND CORRELATION DIES.
#
# WHAT IT DELETES. The handle stops being a function of the value at all: a fresh nonce goes into the MAC
# on every `Wrap`, so two mentions of the SAME document within one boot carry different handles. b3 passes
# harder than ever (the handle is now unguessable in the strongest sense), b2 passes, and the property the
# handle exists to deliver is gone.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. This is the direction a careful person moves when they have just been
# told their handle is an oracle. "Unguessable" is the lesson everyone takes from b3, and per-call
# randomness is the strongest form of it; the contract says so in as many words, because the reviewer
# expected this specific over-correction. It is four lines, it makes a security test pass, and the loss is
# invisible from inside the package — every handle still looks exactly like a handle.
#
# AND THE LOSS IS THE WHOLE OPERATOR-FACING HALF OF RESOLUTION (B). 24SPILL-P1 resolves to "the operator
# gets a COUNT and an OPAQUE HANDLE" instead of the identity. If the handle is per-mention, the withheld
# `target.log` line and the message in the operator's UI can never be matched up, two failures about the
# same document read as two documents, and the operator is left with a diagnostic channel that says a
# number of bytes. A gate that only asserted unguessability would call this an improvement.
#
# G-OPQ-b must go RED on b1 specifically. G-OPQ-a is untouched and stays green.
set -eu

perl -0777 -i -pe 's/\t_, _ = mac\.Write\(\[\]byte\(v\)\) \/\/ hash\.Hash.s Write never returns an error \(documented, stdlib-wide\)/\t_, _ = mac.Write([]byte(v))\n\tnonce := make([]byte, 8) \/\/ MUTANT gopq-b: a fresh handle for every Ref\n\t_, _ = rand.Read(nonce)\n\t_, _ = mac.Write(nonce)/' core/opaque/opaque.go

# --- Verify against CODE. ---------------------------------------------------------------------------
if ! grep -qF 'nonce := make([]byte, 8) // MUTANT gopq-b' core/opaque/opaque.go; then
    echo "gopq-b-a-fresh-handle-per-ref: mutation did not apply — no per-Ref nonce was introduced" >&2
    exit 1
fi
if ! grep -qF '_, _ = mac.Write(nonce)' core/opaque/opaque.go; then
    echo "gopq-b-a-fresh-handle-per-ref: PARTIAL — the nonce exists but does not reach the MAC, so the handle" >&2
    echo "                               is still a function of the value alone and nothing was mutated" >&2
    exit 1
fi
# The value must still reach the MAC: this mutant's claim is that randomness was ADDED, not that the value
# was removed. If the value were gone, b2 would red too and this would be measuring something else.
if ! grep -qF '_, _ = mac.Write([]byte(v))' core/opaque/opaque.go; then
    echo "gopq-b-a-fresh-handle-per-ref: precondition broken — the value no longer reaches the MAC" >&2
    exit 1
fi
exit 0
