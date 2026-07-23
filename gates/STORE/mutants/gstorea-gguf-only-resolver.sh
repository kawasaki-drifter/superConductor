#!/usr/bin/env sh
# MUTANT (G-STOREa) — reintroduce 23STORE-F1: the GGUF-only resolver.
#
# The measured HIGH finding: loadManifest collected the model layer only, so an MLX/NVFP4
# artefact (0 image.model, K image.tensor layers) resolved to a blob set that named none of its
# tensor shards, and the router silently never selected it. This mutant puts the format branch
# BACK: it filters loadManifest's layers loop to the image.model mediaType, so Resolve on an MLX
# artefact returns a set missing every shard. docs/01 §2.3: the artefact is the manifest and EVERY
# blob it names — one path, no branch on mediaType. This is that exact regression.
#
# Target: loadManifest's `for _, l := range m.Layers { blobs = append(...) }` gains a
#   `if l.MediaType != "application/vnd.ollama.image.model" { continue }` guard.
#
# REVIEWER NOTE (2026-07-23, STORE F2 acceptance): re-expressed from the retired `modelMediaType`
# constant to the literal mediaType string. The F2 rewire (2cd0817) legitimately retired
# `resolveModelBlob`/`modelMediaType`, so the original mutant — which referenced `modelMediaType`
# and expected TWO filter sites (one in resolveModelBlob) — no longer applied. The mutant's INTENT
# is unchanged: reintroduce the single-model-layer filter in the SHARED load path. Same measured
# defect, spelled against source the F2 change left in place. Recorded in REVIEW-STORE-F2-accept.md.
set -eu

perl -0pi -e 's/\t\tblobs = append\(blobs, BlobRef\{Digest: l\.Digest\}\)/\t\tif l.MediaType != "application\/vnd.ollama.image.model" {\n\t\t\tcontinue\n\t\t}\n\t\tblobs = append(blobs, BlobRef{Digest: l.Digest})/' services/inference/ollama_store.go

# Verify against CODE (docs/04 #5: never grep a comment). The inserted guard is unique to loadManifest;
# it must appear exactly once after the mutation.
n="$(grep -c 'if l.MediaType != "application/vnd.ollama.image.model"' services/inference/ollama_store.go)"
if [ "${n}" -ne 1 ]; then
    echo "gstorea: expected 1 mediaType filter after mutation, found ${n} — mutation did not apply" >&2
    exit 1
fi
exit 0
