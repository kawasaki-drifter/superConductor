#!/usr/bin/env sh
# MUTANT (G-STOREd) — fold a content hash into Available (the forbidden performance trap).
#
# docs/01 §2.3 implementation constraint: Available is the router's per-routing-decision oracle
# and must be presence/parse ONLY — verification is a load-time act. This mutant replaces
# Available's cheap os.Stat presence check with the full verifyBlob content hash, so a
# present-but-corrupt blob flips Available to false and a ~21 GB artefact hash lands on EVERY
# routing decision. The effect G-STOREd observes: with a corrupt-but-present shard, Available must
# stay true (presence only) while VerifyArtefact fails — this mutation makes Available fail too.
#
# Target: Available's `if _, err := os.Stat(s.blobPath(b.Digest)); err != nil {`
#      -> `if err := s.verifyBlob(b.Digest); err != nil {`
set -eu

perl -0pi -e 's/if _, err := os\.Stat\(s\.blobPath\(b\.Digest\)\); err != nil \{/if err := s.verifyBlob(b.Digest); err != nil {/' services/inference/ollama_store.go

if ! grep -q 'if err := s.verifyBlob(b.Digest); err != nil {' services/inference/ollama_store.go; then
    echo "gstored: Available's presence check was not replaced with a content hash — mutation did not apply" >&2
    exit 1
fi
exit 0
