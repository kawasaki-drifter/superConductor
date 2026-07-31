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
# Target: Available's two-line per-blob presence guard
#     `info, err := os.Stat(s.blobPath(b.Digest))` + `if err != nil || info.Size() == 0 {`
#      -> `if err := s.verifyBlob(b.Digest); err != nil {`
# (The 23GATE-F1 Size()>0 fix reshaped this from a one-line `if _, err := os.Stat(...); err != nil {`
#  into the two-line `info, err :=` form, so this mutant was re-expressed at G-STOREh re-acceptance —
#  the intent is unchanged: fold a content hash into the cheap routing oracle. Replacing BOTH lines
#  drops `info`, so no unused-variable compile-red; the mutant reds by EFFECT, docs/04 #3.)
set -eu

# RE-EXPRESSED at the 24SEC-2 acceptance (2026-07-31), INTENT UNCHANGED. blobPath now returns
# (string, error) — the containment half of 24SEC-2 — so Available's per-blob check is a SIX-line
# derive-then-stat block rather than the two-line form this mutant was pinned to, and it had ROTTED
# (--verify-applies: "the original presence-and-size guard was not removed"). The whole block is
# replaced, not just the stat: leaving the derivation would strand `path` unused and red the mutant at
# COMPILE rather than by effect (docs/04 #3). `os` stays used elsewhere (blobPath, manifestPath), so
# the import does not go stale.
perl -0pi -e 's/\t\tpath, err := s\.blobPath\(b\.Digest\)\n\t\tif err != nil \{\n\t\t\treturn false\n\t\t\}\n\t\tinfo, err := os\.Stat\(path\)\n\t\tif err != nil \|\| info\.Size\(\) == 0 \{/\t\tif err := s.verifyBlob(b.Digest); err != nil {/' services/inference/ollama_store.go

if ! grep -q 'if err := s.verifyBlob(b.Digest); err != nil {' services/inference/ollama_store.go; then
    echo "gstored: Available's presence check was not replaced with a content hash — mutation did not apply" >&2
    exit 1
fi
if grep -q 'info.Size() == 0' services/inference/ollama_store.go; then
    echo "gstored: the original presence-and-size guard was not removed — mutation did not apply" >&2
    exit 1
fi
# AND THE DERIVATION MUST BE GONE FROM Available TOO, or `path` is unused and the RED is a compile
# error rather than the effect G-STOREd observes.
if sed -n '/^func (s \*OllamaStore) Available(/,/^}/p' services/inference/ollama_store.go | grep -q 's.blobPath(b.Digest)'; then
    echo "gstored: Available still derives the blob path — the block was only partly replaced and" >&2
    echo "         the derived variable is now unused; this would red at COMPILE, not by effect" >&2
    exit 1
fi
exit 0
