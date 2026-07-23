#!/usr/bin/env sh
# MUTANT (G-STOREa) — reintroduce 23STORE-F1: the GGUF-only resolver.
#
# The measured HIGH finding: loadManifest collected the model layer only, so an MLX/NVFP4
# artefact (0 image.model, K image.tensor layers) resolved to a blob set that named none of its
# tensor shards, and the router silently never selected it. This mutant puts the format branch
# BACK: it filters the layers loop to modelMediaType, so Resolve on an MLX artefact returns a set
# missing every shard. docs/01 §2.3: the artefact is the manifest and EVERY blob it names — one
# path, no branch on mediaType. This is that exact regression.
#
# Target: loadManifest's `for _, l := range m.Layers { blobs = append(...) }` gains a
#   `if l.MediaType != modelMediaType { continue }` guard.
set -eu

perl -0pi -e 's/\t\tblobs = append\(blobs, BlobRef\{Digest: l\.Digest\}\)/\t\tif l.MediaType != modelMediaType {\n\t\t\tcontinue\n\t\t}\n\t\tblobs = append(blobs, BlobRef{Digest: l.Digest})/' services/inference/ollama_store.go

# Verify against CODE (docs/04 #5: never grep a comment). Before the mutant the mediaType filter
# appears once (in resolveModelBlob); after, twice (the new one in loadManifest).
n="$(grep -c 'if l.MediaType != modelMediaType' services/inference/ollama_store.go)"
if [ "${n}" -ne 2 ]; then
    echo "gstorea: expected 2 mediaType filters after mutation, found ${n} — mutation did not apply" >&2
    exit 1
fi
exit 0
