#!/usr/bin/env sh
# g24h-cross-attribute-sources — a broken read-side filter SMEARS every chunk's sources across chunks: the
# per-source locator query matches all rows EXCEPT this chunk's, so a chunk is attributed OTHER chunks'
# sources. A one-character typo any shippable code could carry: `chunk_id = ?` -> `chunk_id != ?`.
#
# This is the smear the ANTI-VACUOUS half exists to catch: a "fix" that stamps foreign sources onto a chunk
# would pass HALF 2 for the wrong reason (the shared chunk still ends up naming a-early/b-late among others),
# so the gate must independently prove that a DISTINCT document's chunk carries ONLY its own source. Under this
# mutant the solo.txt chunk is attributed a-early.txt and b-late.txt (foreign), which the anti-vacuous half
# refuses — per-source locators must ACCUMULATE per real contributing source, never smear across chunks.
#
# Deletes exactly the property g24h's ANTI-VACUOUS half guards, and is a real read-path bug (store.go, the
# F3C-built consumer seam):
#   - ANTI-VACUOUS (solo not cross-attributed) goes RED — solo.txt's chunk names a-early.txt/b-late.txt.
# "Would this be a real bug someone could ship?" — yes; `=` vs `!=` in a WHERE clause is a classic filter bug,
# and it inverts exactly the containment (this chunk's sources only) the per-source model depends on.
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

python3 - <<'PY'
p = "services/knowledge/store.go"
s = open(p).read()
old = "\t\t   FROM corpus_chunk_source WHERE chunk_id = ? ORDER BY seq`, chunkID)"
new = "\t\t   FROM corpus_chunk_source WHERE chunk_id != ? ORDER BY seq`, chunkID) // MUTANT g24h-cross-attribute-sources (24L24-F3C): smear sources across chunks"
if old not in s:
    raise SystemExit("g24h-cross-attribute-sources: chunkSources WHERE clause not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if "MUTANT g24h-cross-attribute-sources" not in r or "WHERE chunk_id != ?" not in r:
    raise SystemExit("g24h-cross-attribute-sources: mutation did not apply cleanly")
PY
