#!/usr/bin/env sh
# g24g-smear-locator-full-doc — stores a (0, len(text)) locator for every chunk: a span that technically
# "points inside the source" (it IS the source) but locates nothing. This is the docs/04 #15 shape — a field
# populated to satisfy a presence check while carrying no real information. A citation consumer slicing this
# span gets the whole document, not the cited region: "cited to the source" (docs/00 §2) made vacuous.
#
# It deletes exactly the property g24g's LOCATOR anti-vacuous half guards (the span recovers the chunk's OWN
# text, not merely something bracketing the marker) and nothing adjacent:
#   - LocatorPointsInsideSource  goes RED   — string(runes[0:len]) is the whole document, != the chunk's text.
#   - IngestIdentity             stays GREEN — ingest id/timestamp are untouched.
# A gate that only asserted "the span brackets the marker" would stay GREEN here (0<=markerPos<len is true) —
# the tight equality to the chunk's own text is what gives this half teeth. "Would this be a real bug someone
# could ship?" — yes; it is the minimum a lazy locator would degrade to.
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = "        out.append((stripped, start, end))"
new = "        out.append((stripped, 0, len(text)))  # MUTANT g24g-smear-locator-full-doc: whole-doc span"
if old not in s:
    raise SystemExit("g24g-smear-locator-full-doc: locator append not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g24g-smear-locator-full-doc' not in r or 'out.append((stripped, start, end))' in r:
    raise SystemExit("g24g-smear-locator-full-doc: mutation did not apply cleanly")
PY
