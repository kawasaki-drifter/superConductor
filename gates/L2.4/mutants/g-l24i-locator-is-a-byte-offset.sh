#!/usr/bin/env sh
# MUTANT (G24i-4) — the locator is stored as a BYTE offset where docs/02 L2.4 mandates a CHARACTER offset.
#
# 24L24-F3B reproduced at the deterministic stage. `_chunk` still finds each chunk at its true character
# position, but converts the span to the byte length of the prefix — what a writer gets by reading the source
# in binary, or by reasoning about "length" without deciding which unit.
#
# CRITICAL, AND THE REASON THIS MUTANT EARNS ITS PLACE BESIDE THE LIVE g24g ONE: it is INVISIBLE on pure
# ASCII, because there char offset == byte offset. G24i-4's fixture opens "café ☕ über" precisely so the two
# diverge before the first chunk boundary. A mutant that reds only against a multibyte fixture is the
# strongest available evidence that the fixture's multibyte preamble is load-bearing rather than decorative —
# and this arm needs no network, no model and no store, so the defect is caught in CI and not only on the box
# (which is 24L24-P1's whole argument for the deterministic gate existing).
#
# Verified against CODE, run from the repo root, explicit assertion.
set -e

python3 - <<'PY'
p = "ingestion/ingest.py"
s = open(p).read()
old = """        start = text.index(stripped, cursor)  # verbatim substring at/after cursor — its real position
        end = start + len(stripped)
        out.append((stripped, start, end))
        cursor = end"""
new = """        cstart = text.index(stripped, cursor)  # MUTANT g-l24i-locator-is-a-byte-offset (24L24-F3B)
        cend = cstart + len(stripped)
        start = len(text[:cstart].encode("utf-8"))
        end = len(text[:cend].encode("utf-8"))
        out.append((stripped, start, end))
        cursor = cend"""
if old not in s:
    raise SystemExit("g-l24i-locator-is-a-byte-offset: the locator-span block was not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if "MUTANT g-l24i-locator-is-a-byte-offset" not in r or 'text[:cstart].encode("utf-8")' not in r:
    raise SystemExit("g-l24i-locator-is-a-byte-offset: mutation did not apply cleanly")
PY
