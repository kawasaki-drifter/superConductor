#!/usr/bin/env sh
# MUTANT (G-DEK-d) — THE SECOND CONTROL: REOPEN IS REPORTED AND THE BYTES ARE NOT.
#
# `Inspect` still recognises a real mission and still returns `Reopen`; it just does not hand back what it
# read. A gate that asserted "state == Reopen" and stopped would pass this, which is why G-DEK-d compares
# the bytes.
#
# Plausible as shipped code: a refactor slip, and one with no compiler help — the signature keeps its
# `[]byte`, every caller keeps compiling, and the failure appears two layers away as an unwrap error. What
# it costs is legibility at the exact moment an operator needs it: the caller unwraps a zero-length blob,
# `UnsealDEKPersistent` refuses it as tamper (24SEAL-P3), and the box reports a mission that looks
# ATTACKED when the truth is that its own read path dropped the bytes on the floor. A wrong diagnosis
# during an incident is not a small cost, and the shape of it — "the control fired, the effect went past
# it" — is docs/04 #7.
#
# G-DEK-d must go RED.
set -eu

perl -0pi -e 's#\Qreturn blob, Reopen, nil\E#return nil, Reopen, nil#' core/dekblob/dekblob.go

# Verify against CODE: nothing returns the bytes any more.
if grep -qF 'return blob, Reopen, nil' core/dekblob/dekblob.go; then
    echo "g-dek-d-reopen-drops-the-blob: mutation did not apply — Reopen still returns the blob it read" >&2
    exit 1
fi
if ! grep -qF 'return nil, Reopen, nil' core/dekblob/dekblob.go; then
    echo "g-dek-d-reopen-drops-the-blob: mutation did not apply — no Reopen return found at all" >&2
    exit 1
fi

# Over-application, positionally: the zero-length refusal sits immediately above this return inside the
# same switch arm and is G-DEK-e's subject; it must survive, or this mutant certifies two gates and
# neither honestly.
if ! grep -qF 'errBlobEmpty, blobPath)' core/dekblob/dekblob.go; then
    echo "g-dek-d-reopen-drops-the-blob: over-applied — the zero-length refusal (G-DEK-e) was disturbed" >&2
    exit 1
fi
exit 0
