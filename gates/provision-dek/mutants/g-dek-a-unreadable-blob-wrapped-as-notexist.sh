#!/usr/bin/env sh
# MUTANT (G-DEK-a, second shape) — THE REFUSAL SURVIVES AND THE DISCRIMINATOR IS DESTROYED.
#
# `Inspect` still refuses an unreadable blob, but wraps its refusal in `fs.ErrNotExist`. This is a
# thoroughly plausible thing to ship — "the caller already switches on fs.ErrNotExist, so let it see the
# absence" reads like tidiness — and it re-creates 24PROV-P4 exactly one layer down: `fs.ErrNotExist` is
# the ONE discriminator a caller is entitled to treat as "no mission yet" (the contract says so in terms),
# so any caller that does `if errors.Is(err, fs.ErrNotExist) { firstProvision() }` mints a new DEK over a
# blob that demonstrably exists.
#
# It is the shape a gate asserting only "Inspect returned an error" would sail past, which is why G-DEK-a
# asserts on the sentinel as well as on the error. This mutant is what makes that third assertion evidence
# rather than decoration.
#
# G-DEK-a must go RED.
set -eu

perl -0pi -e 's#\Qreturn nil, 0, fmt.Errorf("%w (%s): there IS a directory entry here\E.*?\QerrBlobUnreadable, blobPath, rerr)\E#return nil, 0, fmt.Errorf("dekblob: cannot read the wrapped-DEK blob at %s: %w (%v)", blobPath, fs.ErrNotExist, rerr)#s' \
    core/dekblob/dekblob.go

# Verify against CODE: the refusal is still a refusal (that is the point of this shape), and it now carries
# the sentinel it must never carry.
if ! grep -qF 'fs.ErrNotExist, rerr)' core/dekblob/dekblob.go; then
    echo "g-dek-a-unreadable-blob-wrapped-as-notexist: mutation did not apply — the unreadable-blob refusal does not wrap fs.ErrNotExist" >&2
    exit 1
fi
if grep -qF 'errBlobUnreadable, blobPath, rerr' core/dekblob/dekblob.go; then
    echo "g-dek-a-unreadable-blob-wrapped-as-notexist: mutation did not apply — the original refusal is still there" >&2
    exit 1
fi

# Over-application, positionally: the ENTRY-side refusal added by 24PROV-P5 (G-DEK-g's subject) shares
# the errBlobUnreadable sentinel with this arm and answers a different question; it is distinguished by its
# cause variable, `lerr`, and it must survive.
if ! grep -qF 'errBlobUnreadable, blobPath, lerr' core/dekblob/dekblob.go; then
    echo "g-dek-a-unreadable-blob-wrapped-as-notexist: over-applied — the unexaminable-ENTRY refusal (G-DEK-g) was disturbed" >&2
    exit 1
fi
# ...and the two refusals below this arm are G-DEK-b's and must be untouched.
if ! grep -qF 'errMissionLost, storePath, blobPath' core/dekblob/dekblob.go; then
    echo "g-dek-a-unreadable-blob-wrapped-as-notexist: over-applied — the vanished-blob refusal was disturbed" >&2
    exit 1
fi
exit 0
