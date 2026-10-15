#!/usr/bin/env sh
# MUTANT for G-POST-model-server-body-realistic (CONTRACT.md "Amendment (2026-10-15, 24SERVE-P3): the
# `/api/generate` leg's body must be REALISTIC"): probeModelServer must send a non-empty `model` field on
# its /api/generate leg, matching what a real Ollama actually requires (MEASURED LIVE,
# ops/24SERVE-P3-probe-body-evidence/README.md: POST /api/generate {} -> HTTP 404 "model '' not found").
#
# THE DEFECT: probeModelServer sends an EMPTY model field on /api/generate (reproducing the original
# shipped bug's effect exactly — a real Ollama treats absent and empty `model` identically, both 404).
# model_server reads "unresponsive" on every healthy appliance, unconditionally — the exact
# "always-red verdict" failure this amendment exists to catch, now hidden again behind a probe that
# compiles and runs but never actually completes a real generate call.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/model_server_probe.go"

if ! grep -qF 'Model: modelServerProbeModel(), Prompt: "", Stream: false' "${f}"; then
  echo "mutant g-post-model-server-body-realistic: the genBody Model field not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$f" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = 'Model: modelServerProbeModel(), Prompt: "", Stream: false'
replacement = 'Model: "", Prompt: "", Stream: false'
src = open(path).read()
if anchor not in src:
    print("mutant g-post-model-server-body-realistic: exact anchor not found — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
open(path, "w").write(src)
PYEOF

if ! grep -qF 'Model: "", Prompt: "", Stream: false' "${f}"; then
  echo "mutant g-post-model-server-body-realistic: the empty Model field was not inserted — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: probeModelServer now sends an empty model field on /api/generate, reproducing the 24SERVE-P3 live defect"
