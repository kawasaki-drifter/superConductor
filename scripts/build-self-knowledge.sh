#!/usr/bin/env bash
# build-self-knowledge.sh — builds the appliance's own read-only documentation store at PACKAGE
# time (docs/00 §6, 2026-08-25 row; TASKS.md "Self-knowledge corpus" arc, step 1).
#
#   build-self-knowledge.sh <out_path>
#
# Copies the six operator-facing docs into a scratch dir and runs the SAME ingest seam production
# provisioning uses (scripts/ingest.sh -> ingestion/ingest.py) over them, writing the result to
# <out_path>. This is deliberately the production ingest path, not direct SQL — writing the schema
# by hand duplicates it, which is the trap 24CORPUS-P1 records.
#
# 03-METHOD, 04-ANTIPATTERNS and 06-AUDIT do NOT ship: they are build discipline, not operator
# knowledge an operator asking "what happens when I zeroize?" needs.
#
# FAILS LOUDLY if the resident embed model is not reachable, naming the remedy. A bundle that
# silently ships without self-knowledge is the failure this script exists to prevent — it would be
# invisible until a field operator asked the box about itself.
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "usage: build-self-knowledge.sh <out_path>" >&2
  exit 2
fi
out_path="$1"

root="$(cd "$(dirname "$0")/.." && pwd)"
endpoint="${SC_OLLAMA_ENDPOINT:-http://127.0.0.1:11434/v1}"
model="${SCD_EMBED_MODEL:-nomic-embed-text}"
root_api="${endpoint%/v1}"

# Operator-facing docs only (docs/00 §6 2026-08-25 row). Order is not meaningful.
docs=(
  "docs/00-PRODUCT.md"
  "docs/01-ARCHITECTURE.md"
  "docs/02-DELIVERABLES.md"
  "docs/07-APP-API.md"
  "docs/08-MODEL-BOUNDARY.md"
  "README.md"
)

for d in "${docs[@]}"; do
  if [ ! -f "$root/$d" ]; then
    echo "build-self-knowledge.sh: FAILED — the shipped doc set names '$d' and it does not exist at $root/$d" >&2
    exit 3
  fi
done

# The build box needs the resident embedder up, exactly as a field provision does — the ingest
# seam has no other way to embed a chunk. Checked here, before spawning the pipeline, so the
# failure names the remedy instead of surfacing as an opaque pipeline error two steps down.
if ! curl -fsS -m 5 "${root_api}/api/tags" >/dev/null 2>&1; then
  echo "build-self-knowledge.sh: FAILED — no Ollama reachable at ${root_api}." >&2
  echo "  The self-knowledge store cannot be embedded without the resident model. Start it" >&2
  echo "  (\`ollama serve\`) or point SC_OLLAMA_ENDPOINT at a box that has it running, then retry." >&2
  exit 4
fi
if ! curl -fsS -m 5 "${root_api}/api/tags" | grep -q "\"${model}"; then
  echo "build-self-knowledge.sh: FAILED — Ollama at ${root_api} has no '${model}' model pulled." >&2
  echo "  Run: ollama pull ${model}" >&2
  exit 5
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
srcdir="$work/src"
mkdir -p "$srcdir"
for d in "${docs[@]}"; do
  cp "$root/$d" "$srcdir/$(basename "$d")"
done

out_tmp="$work/self-knowledge.db"
SC_OLLAMA_ENDPOINT="$endpoint" SCD_EMBED_MODEL="$model" "$root/scripts/ingest.sh" "$srcdir" "$out_tmp"

mkdir -p "$(dirname "$out_path")"
mv -f "$out_tmp" "$out_path"
echo "build-self-knowledge.sh: wrote self-knowledge store to $out_path"
