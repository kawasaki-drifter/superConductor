#!/usr/bin/env sh
# g24h-byte-offset-per-source — the 24L24-F3B unit defect reproduced PER SOURCE: the accumulated source's span
# is stored as a BYTE offset where docs/02 L2.4 mandates a CHARACTER offset. A builder who, at the dedup merge,
# measures the new document's offset over its encoded bytes rather than its decoded characters.
#
# The first-seen seed keeps character offsets (untouched), so a-early.txt still recovers; only the accumulated
# b-late.txt source is byte-shifted. b-late.txt has a dense multibyte preamble, so its shared paragraph's byte
# offset (449) far exceeds its character offset (247): a byte-offset span either overshoots the rune count
# (out of range) or rune-slices to the wrong text. INVISIBLE on an ASCII fixture (char == byte) — which is why
# the fixture's b-late.txt is multibyte and the gate asserts the char/byte divergence is real (24L24-F3B teeth).
#
# Deletes exactly the property g24h's HALF 2 unit-discipline guards, nothing adjacent:
#   - HALF 1 (dedup preserved)     stays GREEN — the twins still collapse to ONE chunk.
#   - HALF 2 (per-source recovery) goes  RED   — b-late.txt's byte-offset span mis-slices / overshoots.
#   - a-early.txt (ASCII-ish seed) unaffected  — char == byte there, so only the divergent late doc reds.
# "Would this be a real bug someone could ship?" — yes; the prover measured this exact char/byte mis-cite,
# and it is one field over from the g24g-byte-offset-locator defect, now per accumulated source.
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = "                merged_sources = _merge_sources(rows[i].sources, doc_id, loc_start, loc_end, 0)"
new = ("                merged_sources = _merge_sources(rows[i].sources, doc_id, "
       "len(text[:loc_start].encode(\"utf-8\")), len(text[:loc_end].encode(\"utf-8\")), 0)  "
       "# MUTANT g24h-byte-offset-per-source (24L24-F3B): per-source span stored as BYTE offset")
if old not in s:
    raise SystemExit("g24h-byte-offset-per-source: _merge_sources call not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if "MUTANT g24h-byte-offset-per-source" not in r or "text[:loc_start].encode(\"utf-8\")" not in r:
    raise SystemExit("g24h-byte-offset-per-source: mutation did not apply cleanly")
PY
