#!/usr/bin/env bash
# provision-loadout.sh — the operator step that generates a signed loadout entry with the REAL weights
# digest, read from the Ollama content-addressed store (~/.ollama/models). docs/08 §2 (the digest
# binding), docs/01 §2.3. This is the ONE place the digest is produced; it is never synthesised — the
# gate (gates/L1.3) prints this exact command when its fixture is absent and refuses to invent one.
#
#   provision-loadout.sh <ollama_tag> <name> <tier> <engine> [capability] > loadout.json
#
#   ollama_tag  the tag the router resolves to a weights blob, e.g. olmo3-instruct:7b
#   name        the logical roster nickname, e.g. reason-model
#   tier        T1 | T2 | T3
#   engine      gguf | mlx  — DESCRIPTIVE only (docs/08 §2: never a control)
#   capability  reason (default) | code | embed | rerank | guard | asr
#
# The digest is the sha256 of the MANIFEST FILE bytes — the artefact identity, a Merkle root over every
# blob digest the manifest names (§2.3 DECISION 2026-07-23). That is exactly the stream the store's Open
# yields and router.Serve hashes, so the loadout attests what the tag currently resolves to. `ollama cp`
# a different model onto the tag rewrites the manifest (it now lists different blob digests) → the
# manifest bytes and their sha256 change → Serve fails closed. Generalised from the old single
# image.model-layer digest so an MLX/NVFP4 artefact (no image.model layer, many image.tensor shards) is
# bound by the same one path — 23STORE-F1 F2. Deep per-blob presence/content is VerifyArtefact's
# load-time job (§2.3), not this attestation.
set -euo pipefail

if [ "$#" -lt 4 ]; then
  echo "usage: provision-loadout.sh <ollama_tag> <name> <tier> <engine> [capability]" >&2
  exit 2
fi

tag="$1"; name="$2"; tier="$3"; engine="$4"; capability="${5:-reason}"
models="${OLLAMA_MODELS:-${HOME}/.ollama/models}"

# Resolve <tag> -> manifest path, applying Ollama's [registry/][namespace/]name:tag defaults.
repo="${tag%%:*}"
version="${tag##*:}"
if [ "${version}" = "${tag}" ]; then version="latest"; fi
registry="registry.ollama.ai"; namespace="library"
IFS='/' read -r -a parts <<< "${repo}"
case "${#parts[@]}" in
  1) mname="${parts[0]}" ;;
  2) namespace="${parts[0]}"; mname="${parts[1]}" ;;
  *) registry="${parts[0]}"; mname="${parts[$((${#parts[@]}-1))]}";
     namespace="$(printf '%s/' "${parts[@]:1:$((${#parts[@]}-2))}")"; namespace="${namespace%/}" ;;
esac
manifest="${models}/manifests/${registry}/${namespace}/${mname}/${version}"

if [ ! -f "${manifest}" ]; then
  echo "provision-loadout: no Ollama manifest for ${tag} at ${manifest}" >&2
  echo "  pull it first:  ollama pull ${tag}" >&2
  exit 1
fi

# The manifest digest is the sha256 the router attests and re-computes: it is the sha256 of the manifest
# FILE's raw bytes — the exact stream the store's Open yields and router.Serve hashes. Format-agnostic
# (no image.model layer required), so it binds GGUF and MLX/NVFP4 by the same one path (23STORE-F1 F2).
digest="$(python3 - "$manifest" <<'PY'
import hashlib, sys
with open(sys.argv[1], "rb") as f:
    print(hashlib.sha256(f.read()).hexdigest())
PY
)"

python3 - "$name" "$tag" "$capability" "$tier" "$engine" "$digest" <<'PY'
import json, sys
name, tag, capability, tier, engine, digest = sys.argv[1:7]
print(json.dumps({
    "entries": [{
        "name": name,
        "ollama_tag": tag,
        "capability": capability,
        "tier": tier,
        "origin": "AI2",
        "license": "Apache-2.0",
        "digest": digest,
        "engine": engine,
        "priority": 1,
        "resident": False,
    }]
}, indent=2))
PY
