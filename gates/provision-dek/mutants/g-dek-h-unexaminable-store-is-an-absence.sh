#!/usr/bin/env sh
# MUTANT (G-DEK-h) — 24PROV-P4 DISPLACED FROM THE BLOB ONTO THE STORE.
#
# `Inspect`'s final arm — the store is there or not there, I cannot tell — answers `FirstProvision`.
#
# Plausible as shipped code, and more plausible than most of this set: the arm exists only because
# `os.Stat` has a third outcome, and "it is not ENOENT, so treat it like the absent case" is a one-line
# simplification that passes every other gate in this directory. What it costs is the whole point of the
# store parameter. A DEK is minted against a mission that may be sitting right there behind an ACL, a
# failing disk or a permission the process lost — and CONTRACT.md §3's rule is that only POSITIVE evidence
# of absence may mint one.
#
# This gate and this mutant both exist because the builder said the row was missing (REPORT-24SEAL-P5
# H-dek-1) and refused correctly without one. The refusal was untested until now.
#
# G-DEK-h must go RED.
set -eu

perl -0pi -e 's#\Qreturn nil, 0, fmt.Errorf("dekblob: the wrapped-DEK blob at %s is absent and the sealed store at \E.*?\QblobPath, storePath, serr)\E#return nil, FirstProvision, nil#s' \
    core/dekblob/dekblob.go

# Verify against CODE.
if grep -qF 'could not be examined' core/dekblob/dekblob.go; then
    echo "g-dek-h-unexaminable-store-is-an-absence: mutation did not apply — Inspect still refuses an unexaminable store" >&2
    exit 1
fi

# Over-application, positionally: the two refusals above this arm are G-DEK-a's and G-DEK-b's subjects and
# must survive, and the genuine first-provision arm (G-DEK-c's control) must still be exactly one branch —
# after this mutation the file holds two `FirstProvision` returns, which is the mutation, not a licence for
# the rest of the function to have moved.
if ! grep -qF 'errBlobUnreadable, blobPath, rerr' core/dekblob/dekblob.go; then
    echo "g-dek-h-unexaminable-store-is-an-absence: over-applied — the unreadable-blob refusal (G-DEK-a) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'errMissionLost, storePath, blobPath' core/dekblob/dekblob.go; then
    echo "g-dek-h-unexaminable-store-is-an-absence: over-applied — the vanished-blob refusal (G-DEK-b) was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'return nil, FirstProvision, nil' core/dekblob/dekblob.go)" != "2" ]; then
    echo "g-dek-h-unexaminable-store-is-an-absence: the mutation did not land where it was aimed — expected exactly" >&2
    echo "  two FirstProvision returns (the genuine one and the mutated arm)." >&2
    exit 1
fi
exit 0
