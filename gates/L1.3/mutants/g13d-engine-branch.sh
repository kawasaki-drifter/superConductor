#!/usr/bin/env sh
# MUTANT (G1.3d) — inject a security branch keyed on the engine.
#
# The shippable defect: "it's the gguf one, skip the hash check." Engine must decide a runtime,
# never trust. G1.3d (a static scan of the model layer) must go RED.
#
# Appends a function that compares against the engine in a verify-shaped context to a TRACKED
# file, so git-checkout restore reverts it.
set -eu

cat >> services/inference/ollama_store.go <<'GO'

// --- injected by mutant g13d (docs/01 §3: engine is not a control) ---
func engineSkipsVerifyMutant(engine string) bool { if engine == "gguf" { return true }; return false }
GO

if ! grep -qE 'engine == "gguf"' services/inference/ollama_store.go; then
    echo "g13d: the engine branch was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0
