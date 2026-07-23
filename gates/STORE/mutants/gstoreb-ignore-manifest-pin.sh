#!/usr/bin/env sh
# MUTANT (G-STOREb) — verify the artefact, ignore the pinned manifest identity.
#
# docs/01 §2.3: the loadout pins the manifest's OWN digest (the Merkle root over the layer list).
# This mutant neuters that check so VerifyArtefact accepts ANY manifest on disk whose blobs happen
# to be intact — the "verify the name, not the artefact" regression one level up. The blob loop
# still runs, so the genuine artefact still verifies (both-half stays green); only the wrong-pin
# fail-closed is defeated.
#
# Target: VerifyArtefact's `got != pinnedManifestDigest` -> `false && got != pinnedManifestDigest`
# (never refuses on a manifest-identity mismatch).
set -eu

perl -0pi -e 's/got != pinnedManifestDigest \{/false && got != pinnedManifestDigest {/' services/inference/ollama_store.go

if ! grep -q 'false && got != pinnedManifestDigest {' services/inference/ollama_store.go; then
    echo "gstoreb: the manifest-pin check was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
