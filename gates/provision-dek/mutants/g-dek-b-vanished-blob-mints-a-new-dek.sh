#!/usr/bin/env sh
# MUTANT (G-DEK-b) — THE STORE STOPS BEING EVIDENCE.
#
# The blob is absent and the sealed store is RIGHT THERE, and `Inspect` answers `FirstProvision` anyway.
# This is the builder's H-p3 defect and it is the most plausible bug of the whole set, because it is what
# the OBVIOUS fix looks like: `errors.Is(rerr, fs.ErrNotExist)` at the call site, blob absent ⇒ first
# provision, done. That fix closes 24PROV-P4's read path and leaves this open — which is precisely why
# `Inspect` takes `storePath` at all, and why this mutant is the one that proves the second parameter is
# load-bearing rather than decorative.
#
# What it costs: a fresh random DEK minted for a store already sealed under the old one. The store is then
# permanently unreadable AND the box reports a successful provision — the same silent, unconfirmed
# destruction as 24PROV-P4, arriving through the other half of the truth table. A vanished blob must be
# exactly as loud as a truncated one.
#
# G-DEK-b must go RED.
set -eu

perl -0pi -e 's#\Qreturn nil, 0, fmt.Errorf("%w: store=%s blob=%s\E.*?\QerrMissionLost, storePath, blobPath)\E#return nil, FirstProvision, nil#s' \
    core/dekblob/dekblob.go

# Verify against CODE. errMissionLost's DECLARATION and its doc comment ("Evidence of loss, not of
# newness") are deliberately left in place: a check that grep'd the sentinel's name would find it and
# report success over a refusal that no longer exists (docs/04 #5).
if grep -qF 'errMissionLost, storePath, blobPath' core/dekblob/dekblob.go; then
    echo "g-dek-b-vanished-blob-mints-a-new-dek: mutation did not apply — Inspect still refuses a vanished blob beside a live store" >&2
    exit 1
fi

# Over-application, positionally: the arms either side of this one must survive. Above it, the unreadable
# -blob refusal (G-DEK-a's subject); below it, the refusal for a store that cannot be examined.
if ! grep -qF 'errBlobUnreadable, blobPath, rerr' core/dekblob/dekblob.go; then
    echo "g-dek-b-vanished-blob-mints-a-new-dek: over-applied — the unreadable-blob refusal (G-DEK-a) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'could not be examined' core/dekblob/dekblob.go; then
    echo "g-dek-b-vanished-blob-mints-a-new-dek: over-applied — the unexaminable-store refusal was disturbed" >&2
    exit 1
fi
exit 0
