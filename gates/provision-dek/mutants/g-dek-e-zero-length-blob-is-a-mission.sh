#!/usr/bin/env sh
# MUTANT (G-DEK-e) — A FILE THAT CARRIES NOTHING IS ACCEPTED AS A MISSION.
#
# `Inspect` loses the zero-length refusal, so an empty `.dek` comes back as `(nil, Reopen, nil)`.
#
# Plausible as shipped code, and the contract argues its case out loud: `seal.UnsealDEKPersistent` ALSO
# refuses an empty blob (24SEAL-P3, gated by G-L23m), so deleting this one reads like removing a
# duplicate. The duplication is deliberate and in the fail-closed direction. Without it, a filesystem fact
# — a crashed provision, a full disk, an interrupted copy — is diagnosed by the crypto layer, which can
# only report it as TAMPER. The box then tells an operator that its mission was attacked when what
# actually happened is that a write did not finish, and that is the wrong thing to tell someone at the
# moment they decide whether to zeroize.
#
# G-DEK-e must go RED.
set -eu

# The block's INDENTATION is not part of the anchor. It was `\t\t` when this mutant was written, because
# the zero-length check sat inside the read switch; 24PROV-P5 lifted the read out from under a switch and
# the same block is now at `\t`. A mutant anchored on where the author pressed tab rots on a refactor that
# changes nothing it cares about — REVIEW-24SEAL-P5 §2 reached the same conclusion about backslash
# continuations, and this is that lesson one file over.
perl -0pi -e 's#\n[ \t]*\Qif len(blob) == 0 {\E.*?\QerrBlobEmpty, blobPath)\E\n[ \t]*\}##s' core/dekblob/dekblob.go

# Verify against CODE. errBlobEmpty's declaration and its doc comment ("Neither a mission nor an absence")
# stay exactly where they were, on purpose: a check keyed on the sentinel's NAME would find it and report
# success over a refusal that no longer exists (docs/04 #5, and the reviewer's own mutant #5 was fooled in
# exactly that way).
if grep -qF 'errBlobEmpty, blobPath)' core/dekblob/dekblob.go; then
    echo "g-dek-e-zero-length-blob-is-a-mission: mutation did not apply — Inspect still refuses a zero-length blob" >&2
    exit 1
fi

# Over-application, positionally: Create has its OWN zero-length refusal further down the file (the
# builder's H-dek-3), and this mutant is about the READ side only. If both went, a single mutant would be
# certifying a property no gate here separates.
if ! grep -qF 'refusing to create a zero-length wrapped-DEK blob' core/dekblob/dekblob.go; then
    echo "g-dek-e-zero-length-blob-is-a-mission: over-applied — Create's own zero-length refusal was disturbed" >&2
    exit 1
fi
# ...and the arm this block guarded must still be reachable, or the mutation removed the Reopen path
# instead of the check in front of it and G-DEK-d would red for a reason this mutant is not about.
if ! grep -qF 'return blob, Reopen, nil' core/dekblob/dekblob.go; then
    echo "g-dek-e-zero-length-blob-is-a-mission: over-applied — the Reopen return itself was removed" >&2
    exit 1
fi
exit 0
