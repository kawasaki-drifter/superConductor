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
# REPAIRED at 24L24-F3C acceptance (REVIEW-24L24-F3C-accept.md): the F3C build reshaped this dedup block —
# it now ALSO accumulates a per-source locator (`merged_sources = _merge_sources(...)`), so the pre-F3C `old`
# block no longer matched and this mutant had ROTTED to fail-to-apply (an uncertified gate — the exact
# 24L24-F3B rotted-sibling hazard). Re-pinned to the current block; the mutation (bare `continue`) still
# deletes exactly what g24f guards — provenance recovery. g24f itself is FROZEN and untouched; only its
# mutant's textual anchor moved (docs/03 §3).
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = """                i = by_hash[h]
                merged = _merge_provenance(rows[i].provenance, provenance)
                # The locator must FOLLOW provenance to the new source (24L24-F3C): this source carries the
                # same content at loc_start:loc_end in ITS OWN document, a distinct citable span.
                merged_sources = _merge_sources(rows[i].sources, doc_id, loc_start, loc_end, 0)
                if merged != rows[i].provenance or merged_sources != rows[i].sources:
                    rows[i] = replace(rows[i], provenance=merged, sources=merged_sources)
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
