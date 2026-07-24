#!/usr/bin/env sh
# MUTANT (G-STOREe) — a partial artefact reads as loadable (docs/04 #6).
#
# docs/04 #6: the previous build's reverify verified an empty/partial artefact and returned true.
# This mutant neuters Available's per-blob presence check so a manifest that names an ABSENT shard
# still reports available — the router would select a model whose weights are not all on disk. The
# manifest-parse fail-closed (loadManifest error -> return false) is untouched, so the unparseable
# half stays honest; this defeats specifically the missing-named-blob fail-closed.
#
# Target: Available's per-blob guard `if err != nil || info.Size() == 0 {`
#      -> `if false && (err != nil || info.Size() == 0) {` (never returns false ⇒ a missing named
#         blob reads available).
# (The 23GATE-F1 Size()>0 fix reshaped this into the two-line `info, err :=` + combined-condition
#  form, so this mutant was re-expressed at G-STOREh re-acceptance — intent unchanged: a partial
#  artefact reads as loadable. The `false &&` short-circuit keeps `info`/`err` used (no compile-red)
#  and never evaluates info.Size() on a missing blob where info is nil.)
set -eu

perl -0pi -e 's/\t\tif err != nil \|\| info\.Size\(\) == 0 \{/\t\tif false \&\& (err != nil || info.Size() == 0) {/' services/inference/ollama_store.go

if ! grep -q 'if false && (err != nil || info.Size() == 0) {' services/inference/ollama_store.go; then
    echo "gstoree: Available's per-blob guard was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0
