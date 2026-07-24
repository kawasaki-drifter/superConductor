"""superConductor ingestion — provisioning-time Python (docs/05 §2, A05 zones this directory).

Online, unhurried, OUTSIDE the self-heal path — the one place (with the sandbox) Python is allowed
(docs/05 §2; the core is Python-free, docs/01 §5.3). This package is the deterministic, text-only ingestion
path (operator §6, 2026-07-23): chunk, mandatory provenance, dedup, injection screening, embed via the
resident model, index. Docling-for-PDF, OCR and Whisper are LIVE lanes for a hardware session and are NOT
here.
"""
