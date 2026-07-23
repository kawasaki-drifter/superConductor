#!/usr/bin/env sh
# MUTANT (G-STOREg) — reintroduce the 23STORE-F1 F2 Available/Open SPLIT-BRAIN.
#
# The measured HIGH finding (ADDENDUM F2): round 5 generalised Available() to "manifest parses AND
# every named blob present" (no image.model requirement), but Open() — the seam Router.Serve consumes
# to pull the bytes it hashes — still resolved the SINGLE image.model layer. So an MLX/NVFP4 artefact
# (0 image.model, K image.tensor shards, all present) read Available==true while Open() hard-failed
# "lists no image.model layer": the router could select an artefact it could not serve. The F2 fix
# routed Open through the SAME loadManifest as Available (return the manifest identity bytes), so
# whatever is Available is Openable.
#
# This mutant puts the split-brain BACK: it re-inserts into Open() the "must have an image.model layer"
# guard, so an MLX manifest (no image.model layer) fails Open() while Available() — untouched — still
# reports true. It is a REALISTIC ship-able regression: someone "restoring" the old weights-layer
# requirement to Open without noticing Available no longer carries it. It deletes exactly what G-STOREg
# guards (Available ⇒ Open reachability) and nothing adjacent: Available/Resolve/VerifyArtefact are
# untouched, so G-STOREa..f stay green — only the reachability seam reds.
#
# Surgical by design: it INSERTS a guard before Open's existing `return io.NopCloser(bytes.NewReader
# (raw))` rather than rewriting the body, so `bytes`/`io` stay used and the mutant reds because the
# GATE observes the effect (MLX Open fails), NOT because the package fails to compile (docs/04 #3 —
# a compile-red mutant proves nothing about the gate).
set -eu

perl -0pi -e 's/(\treturn io\.NopCloser\(bytes\.NewReader\(raw\)\), nil)/\tvar mm ollamaManifest\n\t_ = json.Unmarshal(raw, &mm)\n\thasModel := false\n\tfor _, l := range mm.Layers {\n\t\tif l.MediaType == "application\/vnd.ollama.image.model" {\n\t\t\thasModel = true\n\t\t}\n\t}\n\tif !hasModel {\n\t\treturn nil, fmt.Errorf("inference: Ollama manifest for %q lists no image.model layer", tag)\n\t}\n$1/' services/inference/ollama_store.go

# Verify against CODE (docs/04 #5): the inserted image.model guard must be present in Open. It appears
# nowhere else in the file after mutation, so exactly one occurrence proves the mutation took.
n="$(grep -c 'hasModel := false' services/inference/ollama_store.go)"
if [ "${n}" -ne 1 ]; then
    echo "gstoreg: Open's single-image.model guard was not re-inserted (found ${n}) — mutation did not apply" >&2
    exit 1
fi
exit 0
