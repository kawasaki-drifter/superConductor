#!/usr/bin/env sh
# g24h-copy-first-span-to-all — the 24L24-F3C defect reproduced EXACTLY as a shippable bug: when dedup folds a
# duplicate paragraph from a SECOND source onto the surviving chunk, the accumulated SourceRef reuses the
# FIRST-seen source's span instead of the new source's OWN offset in its OWN document.
#
# `_merge_sources` still appends a SourceRef for the new source (so the source is NAMED and provenance is
# intact — g24f stays green), but the span it carries is `existing[0]`'s (the first source's), not this
# document's. This is precisely the pre-F3C data model — one scalar span belonging to the first source, worn
# by every accumulated source. On the multibyte b-late.txt the shared paragraph really sits at char 247; giving
# it a-early.txt's [48,238) rune-slices b-late.txt to the wrong text (its preamble), so a citation
# "b-late.txt @ [48,238)" lands in junk — docs/00 §2 "cited to the source" false for every source but the first.
#
# Deletes exactly the property g24h's HALF 2 (PER-SOURCE RECOVERY) guards, nothing adjacent:
#   - HALF 1 (dedup preserved)              stays GREEN — the twins still collapse to ONE chunk.
#   - HALF 2 (per-source recovery)          goes  RED   — b-late.txt's span rune-slices to the WRONG text.
#   - ANTI-VACUOUS (solo not cross-attrib.) stays GREEN — the solo chunk (first-seen, one source) is untouched.
# "Would this be a real bug someone could ship?" — yes; the prover MEASURED exactly this mis-cite (5fb2afb).
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = "    return existing + (corpus.SourceRef(doc_id, loc_start, loc_end, loc_page),)"
new = ("    return existing + (corpus.SourceRef(doc_id, existing[0].loc_start, existing[0].loc_end, "
       "existing[0].loc_page),)  # MUTANT g24h-copy-first-span-to-all (24L24-F3C)")
if old not in s:
    raise SystemExit("g24h-copy-first-span-to-all: _merge_sources append not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if "existing[0].loc_start" not in r or "MUTANT g24h-copy-first-span-to-all" not in r:
    raise SystemExit("g24h-copy-first-span-to-all: mutation did not apply cleanly")
PY
