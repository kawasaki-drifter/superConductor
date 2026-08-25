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
# FAILS LOUDLY if the resident embed model is not reachable — via ingest.sh's own fail-closed
# pipeline (ingestion/embed.py's EmbedError: "the resident embed model must be present and
# serving"), the SAME channel a field provision fails through. This script reaches the engine
# through NO client of its own: scripts/ingest.sh is already the one declared outbound seam for
# this pipeline (gates/remote-host, reached inside cmd/scd/provision_ingest.go's spawn closure),
# and a second, undeclared way to reach it here would be exactly the "fourth-client direction"
# 24SPILL-P14 exists to catch. A bundle that silently ships without self-knowledge is still
# prevented: `set -euo pipefail` below propagates ingest.sh's non-zero exit straight out of this
# script, so the Xcode build phase that invokes it fails loud.
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "usage: build-self-knowledge.sh <out_path>" >&2
  exit 2
fi
out_path="$1"

root="$(cd "$(dirname "$0")/.." && pwd)"
endpoint="${SC_OLLAMA_ENDPOINT:-http://127.0.0.1:11434/v1}"
model="${SCD_EMBED_MODEL:-nomic-embed-text}"

# ALL of docs/, plus README (docs/00 §6, 2026-08-25 CORRECTION row). Order is not meaningful.
#
# An earlier list shipped six of nine, excluding 03-METHOD/04-ANTIPATTERNS/06-AUDIT as "build
# discipline, not operator knowledge". That split made the appliance an expert on PART of itself and
# the boundary was arbitrary — it is not knowable in advance which question an operator asks about
# their own box. Measured immediately: "What version of Go does superConductor use?" returned
# ungrounded because 05-REPO.md, which states it, was not in the store. The box refused a question
# about itself that its own repository answers.
#
# The cost of shipping everything is a few hundred chunks in a ~1.5 MB store, and the two-store split
# already keeps appliance documentation out of a mission answer's citations.
docs=(
  "docs/00-PRODUCT.md"
  "docs/01-ARCHITECTURE.md"
  "docs/02-DELIVERABLES.md"
  "docs/03-METHOD.md"
  "docs/04-ANTIPATTERNS.md"
  "docs/05-REPO.md"
  "docs/06-AUDIT.md"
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
