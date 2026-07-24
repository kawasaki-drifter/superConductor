"""Embedding via the already-provisioned resident model (docs/01 §7, docs/02 L2.4 (d)).

Every chunk is embedded — "embed, index" (docs/02 L2.4), and a chunk without an embedding is not silently
indexed (invariant (d), fail-closed). The embedder is the always-resident Nomic model (docs/01 §7,
docs/02 L2.5), reached over the LOCAL Ollama host. This is why gates/L2.4 is LIVE (CONTRACT.md §4): observing
ingestion's effect requires running ingestion, and ingestion mandatorily embeds — so a real run needs the
resident embedder, exactly as gates/compute needs the real sandbox.

Deliberately pure stdlib (urllib): the deterministic text-only path pulls in NO third-party package, so it
runs with no pip, no wheelhouse, no network download — only the LOCAL, already-resident model. Docling/OCR/
Whisper (the LIVE lanes) are where the uv wheelhouse earns its keep; they are not in this path.
"""

from __future__ import annotations

import json
import os
import struct
import urllib.error
import urllib.request

# The provisioned embed model and the local host. Overridable for a differently-provisioned box, but the
# DEFAULT is a resident model on localhost — never a remote endpoint, never a download.
_EMBED_MODEL = os.environ.get("SCD_EMBED_MODEL", "nomic-embed-text")
_OLLAMA_HOST = os.environ.get("OLLAMA_HOST", "http://localhost:11434").rstrip("/")


class EmbedError(RuntimeError):
    """A chunk could not be embedded. Ingestion FAILS CLOSED on this — no half-embedded corpus is written."""


def embed(text: str) -> list[float]:
    """Return the embedding vector for one chunk. Raises EmbedError on any failure — the caller must not
    swallow it: a chunk that cannot be embedded is not silently indexed (docs/02 L2.4 (d))."""
    payload = json.dumps({"model": _EMBED_MODEL, "prompt": text}).encode("utf-8")
    req = urllib.request.Request(
        _OLLAMA_HOST + "/api/embeddings",
        data=payload,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    try:
        with urllib.request.urlopen(req, timeout=120) as resp:
            body = json.loads(resp.read().decode("utf-8"))
    except (urllib.error.URLError, OSError, ValueError) as e:
        raise EmbedError(
            f"embed via {_EMBED_MODEL} at {_OLLAMA_HOST} failed: {e}. The resident embed model must be "
            f"present and serving (docs/02 L2.5 — always-resident); this is the LIVE dependency CONTRACT §4 names."
        ) from e

    vec = body.get("embedding")
    if not isinstance(vec, list) or not vec:
        raise EmbedError(f"embed via {_EMBED_MODEL} returned no vector for a chunk — refusing to index it unembedded")
    return [float(x) for x in vec]


def pack(vec: list[float]) -> bytes:
    """Pack an embedding as little-endian float32 bytes for BLOB storage. Dimension travels alongside (the
    store column), so this is a raw contiguous vector — not a self-describing format that a reader must trust."""
    return struct.pack("<%df" % len(vec), *vec)
