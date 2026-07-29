#!/usr/bin/env sh
# MUTANT (G-DEK-f, second half) — A SECOND COPY OF THE WRAPPED DEK IS LEFT ON DISK.
#
# `Create` stops removing its temporary. The blob is still published correctly and every functional
# assertion still passes; what changes is that the directory now holds two files carrying the same wrapped
# key material.
#
# This is a bug someone ships without noticing, and with `os.Link` as the publish it is easier to ship
# than usual: link does not consume the source the way rename does, so the temp survives by default and
# the cleanup is a separate act of remembering. What it costs is the thing the whole unit protects. The
# crypto-shred removes `wrappedPath` and nothing else (`provision.go`), so an operator who zeroizes —
# behind the confirm boundary, believing the mission destroyed — leaves a complete second copy of the
# wrapped DEK beside the store. docs/00 §3's "destroying the key destroys the data" is about the SE key;
# this leaves the OTHER half of the pair sitting in the same directory under a name nobody sweeps.
#
# G-DEK-f must go RED.
set -eu

perl -0pi -e 's#\n\t\Qdefer func() { _ = os.Remove(tmpName) }()\E##' core/dekblob/dekblob.go

# Verify against CODE. The five-line comment above the defer — "Unconditionally, on EVERY path including
# success: a leftover temp is a second copy of the wrapped DEK at rest" — stays, on purpose: it is the
# clearest possible statement of a guarantee the code no longer provides (docs/04 #5).
if grep -qF 'os.Remove(tmpName)' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-leaves-its-temp-behind: mutation did not apply — the temp is still removed" >&2
    exit 1
fi

# Over-application, positionally: the publish and the refusal must both be untouched, or this reds the
# other half of G-DEK-f and certifies the wrong property.
if ! grep -qF 'os.Link(tmpName, blobPath)' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-leaves-its-temp-behind: over-applied — the os.Link publish was disturbed" >&2
    exit 1
fi
if ! grep -qF 'os.Lstat(blobPath)' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-leaves-its-temp-behind: over-applied — Create's existing-blob refusal was disturbed" >&2
    exit 1
fi
if ! grep -qF 'tmpName := tmp.Name()' core/dekblob/dekblob.go; then
    echo "g-dek-f-create-leaves-its-temp-behind: over-applied — the temp file itself was removed, not its cleanup" >&2
    exit 1
fi
exit 0
