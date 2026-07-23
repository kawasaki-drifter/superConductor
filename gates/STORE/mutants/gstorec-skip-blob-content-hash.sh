#!/usr/bin/env sh
# MUTANT (G-STOREc) — presence-only verification: never hash a named blob's CONTENT.
#
# The load-bearing gate. This mutant makes verifyBlob check only that the blob is present (os.Open
# succeeds) and drops the content-hash comparison, so a blob whose bytes were tampered while the
# manifest digest stayed intact verifies OK. That is docs/04 #7 at the artefact layer — tampered
# weights served under a matching manifest — and defeats Merkle completeness (every named blob's
# CONTENT is in the check). The manifest-pin check is untouched, so this is specifically the
# "manifest matches, therefore trust the blobs" defect.
#
# Target: verifyBlob's `got != digest` -> `false && got != digest` (content mismatch never fails).
set -eu

perl -0pi -e 's/got != digest \{/false && got != digest {/' services/inference/ollama_store.go

if ! grep -q 'false && got != digest {' services/inference/ollama_store.go; then
    echo "gstorec: the blob content-hash check was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
