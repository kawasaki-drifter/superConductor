#!/usr/bin/env sh
# MUTANT (G-STOREe) — a partial artefact reads as loadable (docs/04 #6).
#
# docs/04 #6: the previous build's reverify verified an empty/partial artefact and returned true.
# This mutant neuters Available's per-blob presence check so a manifest that names an ABSENT shard
# still reports available — the router would select a model whose weights are not all on disk. The
# manifest-parse fail-closed (loadManifest error -> return false) is untouched, so the unparseable
# half stays honest; this defeats specifically the missing-named-blob fail-closed.
#
# Target: Available's `if _, err := os.Stat(s.blobPath(b.Digest)); err != nil {`
#      -> `if _, err := os.Stat(s.blobPath(b.Digest)); false && err != nil {` (never returns false).
set -eu

perl -0pi -e 's/if _, err := os\.Stat\(s\.blobPath\(b\.Digest\)\); err != nil \{/if _, err := os.Stat(s.blobPath(b.Digest)); false && err != nil {/' services/inference/ollama_store.go

if ! grep -q 'os.Stat(s.blobPath(b.Digest)); false && err != nil {' services/inference/ollama_store.go; then
    echo "gstoree: Available's presence check was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
