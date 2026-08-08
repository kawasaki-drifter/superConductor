#!/usr/bin/env sh
# MUTANT (G-DEK-i) — THE WILDCARD RESTORED.
#
# `Inspect` stops consulting the store on the blob-PRESENT diagonal: a live wrapped-DEK blob beside a
# missing sealed store answers `Reopen`, byte-identically to a live blob beside a live store. The caller is
# handed two states in one value and no amount of care downstream can separate them, because the
# distinction is not in what it was given.
#
# What it costs, MEASURED in SE custody — the STRONGEST configuration this product has (prover pass 95 §1):
# the wrapped DEK survives at <store>.dek, `Inspect` says Reopen, the DEK unwraps, the sealed open reads
# the absent store as cold, and the appliance re-seals a fresh EMPTY store under that same DEK.
# Provisioned-and-healthy over a destroyed audit trail. This contract's own row 4 convicts it from the
# other side: "A missing blob beside a live store is evidence of loss, not of newness — it must be exactly
# as loud as a truncated one."
#
# Plausible as shipped code because IT WAS THE CODE, for four contract-rounds, and not by oversight:
# CONTRACT.md §3 row 1 wrote the store axis as `anything` on this exact row, so no gate here could reach
# the corner and g-dek-b mutates the OTHER diagonal. ⭐ AN AXIS A FROZEN CONTRACT WRITES AS `anything` IS
# AN AXIS NO GATE OR MUTANT CAN REACH. This mutant is what stops that being true again.
#
# G-DEK-i must go RED.
set -eu

perl -0pi -e 's#\tif _, serr := os.Stat\(storePath\); serr != nil && errors.Is\(serr, fs.ErrNotExist\) \{\n\t\treturn blob, ReopenStoreAbsent, nil\n\t\}\n##s' \
    core/dekblob/dekblob.go

# Verify against CODE. The State constant, its twenty lines of doc comment, its String() case and
# cmd/scd's handling of it are ALL still there and are left there deliberately: a check that grep'd the
# identifier would find four of them and report success over a state `Inspect` can no longer return
# (docs/04 #3 — a name pointing at nothing, which is the defect this project's own mutant runner was built
# after).
if grep -qF 'return blob, ReopenStoreAbsent, nil' core/dekblob/dekblob.go; then
    echo "g-dek-i-the-store-axis-goes-back-to-being-a-wildcard: mutation did not apply — Inspect can still return ReopenStoreAbsent" >&2
    exit 1
fi
if grep -qF 'if _, serr := os.Stat(storePath); serr != nil' core/dekblob/dekblob.go; then
    echo "g-dek-i-the-store-axis-goes-back-to-being-a-wildcard: mutation did not apply — the store axis is still consulted on the blob-present diagonal" >&2
    exit 1
fi

# Over-application, measured as properties. The blob-present diagonal must still ARRIVE somewhere — this
# mutant collapses two answers into one, it does not remove the answer.
if [ "$(grep -cF 'return blob, Reopen, nil' core/dekblob/dekblob.go)" != "1" ]; then
    echo "g-dek-i-the-store-axis-goes-back-to-being-a-wildcard: over-applied — the ordinary reopen return is not exactly one, so the diagonal no longer terminates where this mutant claims" >&2
    exit 1
fi
# The three refusals and the one accept that the other eight arms of this unit rest on are not this
# mutant's subject and must be found intact.
if ! grep -qF 'errBlobUnreadable, blobPath, rerr' core/dekblob/dekblob.go; then
    echo "g-dek-i-the-store-axis-goes-back-to-being-a-wildcard: over-applied — the unreadable-blob refusal (G-DEK-a) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'errMissionLost, storePath, blobPath' core/dekblob/dekblob.go; then
    echo "g-dek-i-the-store-axis-goes-back-to-being-a-wildcard: over-applied — the vanished-blob refusal (G-DEK-b) was disturbed" >&2
    exit 1
fi
if ! grep -qF "A store that cannot be stat'd" core/dekblob/dekblob.go; then
    echo "g-dek-i-the-store-axis-goes-back-to-being-a-wildcard: over-applied — the unexaminable-store refusal (G-DEK-h) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'return nil, FirstProvision, nil' core/dekblob/dekblob.go; then
    echo "g-dek-i-the-store-axis-goes-back-to-being-a-wildcard: over-applied — the genuine first-provision accept (G-DEK-c) was disturbed" >&2
    exit 1
fi
exit 0
