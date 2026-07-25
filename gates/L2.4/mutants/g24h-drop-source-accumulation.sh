#!/usr/bin/env sh
# g24h-drop-source-accumulation — the 24L24-F3C state before the fix: dedup accumulates the second source's
# NAME (provenance) but NOT its per-source locator. The locator does not follow provenance to the new source.
#
# At the dedup branch, `merged_sources` is left as the surviving chunk's existing tuple (the first source only)
# instead of `_merge_sources(...)` accumulating the new document's own span. Provenance still accumulates, so
# the chunk still NAMES b-late.txt (g24f green) — but b-late.txt carries NO SourceRef, so it cannot be cited
# INTO. docs/02 L2.4 requires a locator that points inside EVERY named source; a named source with no offset
# is exactly the "two sources shown, one offset" defect (24L24-F3C).
#
# Deletes exactly the property g24h's HALF 2 guards, and NOTHING adjacent:
#   - HALF 1 (dedup preserved)     stays GREEN — the twins still collapse to ONE chunk, naming both sources.
#   - HALF 2 (per-source recovery) goes  RED   — b-late.txt is named but carries NO per-source locator.
#   - g24f (provenance recovery)   stays GREEN — provenance still accumulates b-late.txt.
# "Would this be a real bug someone could ship?" — yes; it is the literal pre-F3C behaviour the reviewer gated.
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = "                merged_sources = _merge_sources(rows[i].sources, doc_id, loc_start, loc_end, 0)"
new = "                merged_sources = rows[i].sources  # MUTANT g24h-drop-source-accumulation (24L24-F3C): locator does not follow provenance"
if old not in s:
    raise SystemExit("g24h-drop-source-accumulation: _merge_sources call not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if "MUTANT g24h-drop-source-accumulation" not in r or "_merge_sources(rows[i].sources" in r:
    raise SystemExit("g24h-drop-source-accumulation: mutation did not apply cleanly")
PY
