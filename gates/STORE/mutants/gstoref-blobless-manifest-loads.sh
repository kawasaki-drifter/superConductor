#!/usr/bin/env sh
# MUTANT (G-STOREf) — a manifest naming ZERO blobs reads as loadable+verified again (docs/04 #6).
#
# docs/04 #6: the previous build verified an empty/partial artefact and returned true. The builder's
# fix (round 2, 232f992) added ONE fail-closed guard in loadManifest — the SHARED read path — so a
# valid-JSON manifest that names no config digest and no layers (`{"schemaVersion":2}`) errors, and
# Available / VerifyArtefact / Resolve all fail closed at once. This mutant neuters that guard so a
# blobless manifest falls through to `return raw, blobs, nil` (blobs empty): Available==true and
# VerifyArtefact==nil against the artefact's own pin — the vacuous-truth hole, reintroduced verbatim.
# It is format-agnostic: it does NOT touch the mediaType/which-layer question, only the ">=1 blob"
# rule, so it deletes exactly what G-STOREf guards and nothing adjacent (the missing-shard presence
# check G-STOREe guards, and the manifest-parse fail-closed, both stay intact).
#
# Target: loadManifest's zero-blob fail-closed
#      `if len(blobs) == 0 {`  ->  `if false && len(blobs) == 0 {`  (guard never fires; the
#      unreachable errorf body still compiles, so the only change is the effect: empty artefact loads).
set -eu

perl -0pi -e 's/if len\(blobs\) == 0 \{/if false && len(blobs) == 0 {/' services/inference/ollama_store.go

if ! grep -q 'if false && len(blobs) == 0 {' services/inference/ollama_store.go; then
    echo "gstoref: loadManifest's zero-blob guard was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
