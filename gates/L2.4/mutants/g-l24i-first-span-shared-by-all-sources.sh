#!/usr/bin/env sh
# MUTANT (G24i-3, the per-source LOCATOR half) — every contributing source inherits the FIRST one's span.
#
# `_merge_sources` keys on "is there anything here already" instead of on `doc_id`, so the second source is
# never appended and its own offset is lost. The chunk still NAMES both documents (24L24-F1 holds), so the
# provenance string looks perfect; only the span is wrong, and only for every source after the first.
#
# This is 24L24-F3C: the same paragraph sits at a DIFFERENT offset in each document, so a shared span
# mis-cites all but the first source. It is the failure that is hardest to see from the outside, because the
# citation names a real document and points at real text — just not the text that was quoted. docs/00 §2
# calls a cited answer whose source cannot be named the worst failure here; this one is worse to detect,
# because the answer CAN name its source and the name is right.
#
# Deliberately distinct from g-l24i-dedup-keeps-only-the-newest-source: that one reds G24i-3's FIRST
# assertion (the names), this one reds its THIRD (the spans). Two sites, one gate, and between them they
# show the gate is not passing on the strength of the name check alone.
#
# Verified against CODE, run from the repo root, explicit assertion.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = """    if any(s.doc_id == doc_id for s in existing):
        return existing"""
new = """    if existing:  # MUTANT g-l24i-first-span-shared-by-all-sources (24L24-F3C reintroduced)
        return existing"""
if old not in s:
    raise SystemExit("g-l24i-first-span-shared-by-all-sources: the _merge_sources key was not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if "MUTANT g-l24i-first-span-shared-by-all-sources" not in r:
    raise SystemExit("g-l24i-first-span-shared-by-all-sources: mutation did not apply cleanly")
if "if any(s.doc_id == doc_id for s in existing):" in r:
    raise SystemExit("g-l24i-first-span-shared-by-all-sources: the doc_id key survived")
PY
