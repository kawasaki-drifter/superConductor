# Dedicated eval embedding server (24RETR-P4 Phase 1, Option 4)

The live Ollama instance (port 11434) serves `nomic-embed-text` with a hard 2048-token batch-size
ceiling (`llama-server ... -c 2048 -b 2048 -ub 2048`) that a small fraction of real corpus chunks
(dense tables, dot-leader TOC blocks) can exceed. Rather than reconfigure the live server — which
would affect whatever else on the box depends on it — this stands up a second, isolated embedding
path with generous headroom, used ONLY by an isolated eval `scd` instance's `SC_OLLAMA_ENDPOINT`.

## Launch

```bash
# 1. Dedicated llama-server, own port, large context/batch, using the same already-pulled GGUF blob
#    Ollama itself uses (find the blob path via `ollama show nomic-embed-text --modelfile`, the `FROM`
#    line, or `ls ~/.ollama/models/blobs/` and match by size/digest against `ollama list`).
/Applications/Ollama.app/Contents/Resources/llama-server \
  --model ~/.ollama/models/blobs/sha256-<nomic-embed-text's blob digest> \
  --port 39482 --host 127.0.0.1 --no-webui --embedding \
  -c 16384 -b 16384 -ub 16384 --log-verbosity 2 &

# 2. The shim: translates Ollama's /api/embeddings request/response shape (what ingestion/embed.py
#    speaks, unmodified) to llama-server's native /embedding endpoint.
python3 ollama_shim.py &   # listens on 39483, forwards to 39482

# 3. Point ingestion at it (no product code changes needed):
SC_OLLAMA_ENDPOINT=http://127.0.0.1:39483/v1 \
SCD_PYTHON=/opt/homebrew/var/sc-docling/venv/bin/python3.11 \
SC_DOCLING_ARTIFACTS=/opt/homebrew/var/sc-docling/models \
bash scripts/ingest.sh <pdf_corpus_dir> <fresh_store_path>
```

**Verify before committing to a full ingest**: re-embed the three largest real chunks in the target
corpus against the dedicated path directly (`POST :39482/embedding` with `{"content": "..."}`) — if
those succeed, the ceiling is no longer the constraint.

The live Ollama instance and every model registered on it are never touched by any of this — a
completely separate process, separate port, separate (larger) launch flags.
