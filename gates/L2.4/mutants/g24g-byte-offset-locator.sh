#!/usr/bin/env sh
# g24g-byte-offset-locator — stores the locator as a BYTE offset where docs/02 L2.4 mandates a CHARACTER
# offset. This is the 24L24-F3B defect reproduced as a shippable bug: a builder who computes offsets over the
# encoded bytes (or reads the source in binary) instead of over the decoded str.
#
# `_chunk` still finds each chunk at its true CHARACTER position (cursor stays a str index, so text.index keeps
# working), but the stored span is converted to the byte length of the prefix — so on any UTF-8 document with
# non-ASCII before the chunk, loc_start/loc_end are byte offsets, larger than the character offsets the store
# and every consumer read as characters.
#
# It deletes exactly the property g24g's LOCATOR half guards (the locator recovers the chunk's text in the
# STORED UNIT) and nothing adjacent:
#   - LocatorPointsInsideSource  goes RED   — on located.txt (multibyte) the byte-offset End (~1750) overshoots
#                                             the 1475-rune count, and the rune-slice is not the chunk's text.
#   - IngestIdentity             stays GREEN — ingest id/timestamp are untouched.
# CRITICAL: this mutant would be INVISIBLE on a pure-ASCII fixture (char offset == byte offset), which is why
# the fixture had to become multibyte — the whole point of the 24L24-F3B re-authoring. "Would this be a real
# bug someone could ship?" — yes; the prover measured exactly this mis-cite on a multilingual document.
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = """        start = text.index(stripped, cursor)  # verbatim substring at/after cursor — its real position
        end = start + len(stripped)
        out.append((stripped, start, end))
        cursor = end"""
new = """        cstart = text.index(stripped, cursor)  # MUTANT g24g-byte-offset-locator (24L24-F3B): store BYTE offsets
        cend = cstart + len(stripped)
        start = len(text[:cstart].encode("utf-8"))
        end = len(text[:cend].encode("utf-8"))
        out.append((stripped, start, end))
        cursor = cend"""
if old not in s:
    raise SystemExit("g24g-byte-offset-locator: locator-span block not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g24g-byte-offset-locator' not in r or 'text[:cstart].encode("utf-8")' not in r:
    raise SystemExit("g24g-byte-offset-locator: mutation did not apply cleanly")
PY
