#!/usr/bin/env bash
# ingest.sh — the frozen ingestion seam (gates/L2.4/CONTRACT.md §2, docs/02 L2.4).
#
#   ingest.sh <corpus_dir> <store_path>
#
# A thin, Go-free wrapper into ingestion/ (Python, A05). Runs the deterministic text-only provisioning
# pipeline over every document in <corpus_dir> — mandatory provenance, injection screening, dedup, embed via
# the resident model, index — and writes the provisioned corpus into <store_path> using the schema the
# serving store reads (services/knowledge/store.go corpus_chunk). Fail-closed: exits NON-ZERO if any document
# cannot be fully ingested, leaving no half-provenanced corpus.
#
# The deterministic path is pure stdlib (sqlite3, urllib to the LOCAL resident embedder) — no pip, no network
# download. So we run the module with a plain interpreter and do NOT `uv sync` (which would touch the
# network). ${SCD_PYTHON} overrides the interpreter for a differently-provisioned box; uv + the vendored
# wheelhouse are the Docling/OCR/Whisper (LIVE) lanes' concern, not this path's.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: ingest.sh <corpus_dir> <store_path>" >&2
  exit 2
fi

corpus_dir="$1"
store_path="$2"

root="$(cd "$(dirname "$0")/.." && pwd)"
python="${SCD_PYTHON:-python3}"

# Run from the repo root so `-m ingestion.ingest` resolves the package. The interpreter's exit code is the
# seam's exit code — the pipeline's own fail-closed decision propagates unchanged.
cd "${root}"
exec "${python}" -m ingestion.ingest "${corpus_dir}" "${store_path}"
