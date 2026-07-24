#!/usr/bin/env sh
# g24f-drop-provenance-accumulation — reverts the 24L24-F1 fix: dedup discards a duplicate chunk WHOLE again,
# throwing away the contributing document's provenance.
#
# This is the measured HIGH defect 24L24-F1 reproduced exactly (the pre-3f9f314 behaviour). When a
# byte-identical twin's chunk hashes to one already seen, the fix ACCUMULATES the twin's provenance onto the
# surviving chunk (chunk↔provenance many-to-many). This mutant deletes that accumulation and restores the bare
# `continue`, so the second source vanishes from the store — an ingested document recoverable from nowhere.
#
# It deletes exactly the property g24f's load-bearing half 2 (RECOVERY) guards, and NOTHING adjacent:
#   - half 1 (dedup preserved)  stays GREEN — the twins still collapse to ONE chunk (this mutant keeps `continue`).
#   - half 2 (recovery)         goes  RED   — twin-b.txt is no longer recoverable from the surviving chunk.
#   - half 3 (accuracy)         stays GREEN — the solo chunk is untouched, still attributed only to itself.
# So a red here means the recovery half, specifically, has teeth. "Would this be a real bug someone could
# ship?" — yes; it is the exact regression Dave measured and marked HIGH.
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = """                i = by_hash[h]
                merged = _merge_provenance(rows[i].provenance, provenance)
                if merged != rows[i].provenance:
                    rows[i] = replace(rows[i], provenance=merged)
                continue"""
new = "                continue  # MUTANT g24f-drop-provenance-accumulation: discard duplicate WHOLE (24L24-F1)"
if old not in s:
    raise SystemExit("g24f-drop-provenance-accumulation: provenance-accumulation block not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if new not in r or "_merge_provenance(rows[i].provenance" in r:
    raise SystemExit("g24f-drop-provenance-accumulation: mutation did not apply cleanly")
PY
