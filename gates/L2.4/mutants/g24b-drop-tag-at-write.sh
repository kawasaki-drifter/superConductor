#!/usr/bin/env sh
# g24b-drop-tag-at-write — the injection tag is dropped at the corpus persistence boundary.
#
# The screener still fires and stamps the ChunkRow, but corpus.write() writes "" into the injection_tag
# column instead of the row's real tag. This is the SECOND end of the seam g24b guards (CONTRACT.md §3 (b) /
# the g24b header: "a screener that never flags, OR a read path that drops the column, ... makes the
# containment cosmetic"). The L2.4-owned write end of "the tag TRAVELS end to end": the flag is computed but
# never lands on the artefact, so Retrieve hands assembly an unflagged injection chunk. This is the distinct,
# load-bearing "travels" defect — different from a screener that never fires. Reds the positive half; the
# clean half is unaffected (clean tags were "" anyway).
#
# Run from repo root. Applies + verifies against CODE. Explicit assert, not `grep && exit 1`.
set -e

# NOTE (24L24-F3B acceptance, 2026-07-25): the 24L24-F3 build extended the corpus_chunk INSERT from a 5-tuple
# to a 10-tuple (loc_start/loc_end/loc_page/ingest_id/ingest_time), so the injection_tag element is now the
# first line of a multi-line tuple ("r.injection_tag," not "r.injection_tag),"). The target below tracks the
# CURRENT shape; the mutation is unchanged in effect (write "" into injection_tag). A reshape rotting a frozen
# gate's mutant is the 23STORE-F5 "fail-to-apply = uncertified gate" hazard — repaired here, not the gate.
python3 - <<'PY'
p = "ingestion/corpus.py"
s = open(p).read()
old = "                (r.id, r.doc_id, r.text, r.provenance, r.injection_tag,"
new = '                (r.id, r.doc_id, r.text, r.provenance, "",  # MUTANT g24b-drop-tag-at-write'
if old not in s:
    raise SystemExit("g24b-drop-tag-at-write: target INSERT tuple not found in %s" % p)
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if new not in r or old in r:
    raise SystemExit("g24b-drop-tag-at-write: mutation did not apply cleanly")
PY
