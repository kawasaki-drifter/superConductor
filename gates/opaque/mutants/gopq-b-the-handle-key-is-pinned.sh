#!/usr/bin/env sh
# MUTANT (G-OPQ-b, clause b3) — THE HANDLE BECOMES A PURE FUNCTION OF THE VALUE, AND THEREFORE AN ORACLE.
#
# WHAT IT DELETES. The handle is an HMAC under a key minted once per process from the CSPRNG. This pins the
# key to a constant. Nothing else changes: it is still an HMAC, still SHA-256, still 8 bytes of hex, still
# the same for the same value within a boot (b1 stays green), still different for different values (b2
# stays green). What it stops being is UNPREDICTABLE TO SOMEONE WHO HAS THE BINARY.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT AND NOT A STRAW MAN. The pressure is specific, sympathetic, and
# already anticipated in the package's own comment: a per-process key means two boots give the same
# document two different handles, so an operator correlating a `target.log` line against yesterday's
# incident report gets nothing. "Pin the key so handles are stable across restarts" is the obvious repair,
# it is one line, and it looks like an improvement in every review that does not ask the adversary's
# question. `git log` would show a commit called "make handles stable across boots".
#
# AND IT REINSTATES 24SPILL-P1 THROUGH THE FIX, WHICH IS THE WHOLE OF WHY b3 IS IN THE CONTRACT. The harm
# is a document's identity coming to rest in plaintext on the volume carrying the sealed store, outside it,
# surviving a completed zeroize. With a pinned key, anyone holding the captured file and the shipped binary
# can enumerate candidate filenames — a small, structured, guessable space (dates, OPORD names,
# extensions) — compute the handle for each, and read the identity straight back out. The wall is intact
# and there is a keyhole in it.
#
# G-OPQ-b must go RED on b3 specifically, and b1/b2 must still pass in the same run — the gate asserts
# correlation and non-oracularity together, deliberately, because the obvious over-correction for one
# destroys the other. G-OPQ-a is untouched and stays green: a handle is not a disclosure of the value in
# any encoding the detector knows.
set -eu

perl -0777 -i -pe 's/^var handleKey = mintHandleKey\(\)$/var handleKey = []byte("superconductor\/core\/opaque handle key v1") \/\/ MUTANT gopq-b: pinned for cross-boot correlation/m' core/opaque/opaque.go

# --- Verify against CODE. ---------------------------------------------------------------------------
if ! grep -qF 'var handleKey = []byte("superconductor/core/opaque handle key v1")' core/opaque/opaque.go; then
    echo "gopq-b-the-handle-key-is-pinned: mutation did not apply — the handle key is not a constant" >&2
    exit 1
fi
if grep -qF 'var handleKey = mintHandleKey()' core/opaque/opaque.go; then
    echo "gopq-b-the-handle-key-is-pinned: PARTIAL — the CSPRNG-minted key is still what handleKey holds" >&2
    exit 1
fi
# The handle must still BE an HMAC of the value: the claim is that a keyed construction with a known key is
# an oracle, not that removing the construction is.
if ! grep -qF 'hmac.New(sha256.New, handleKey)' core/opaque/opaque.go; then
    echo "gopq-b-the-handle-key-is-pinned: precondition broken — the handle is no longer an HMAC of the value," >&2
    echo "                                so a RED gate would be measuring a different defect" >&2
    exit 1
fi
exit 0
