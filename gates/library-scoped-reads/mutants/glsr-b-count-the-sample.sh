#!/usr/bin/env sh
# MUTANT (glsr-b-count-the-sample) — CONTRACT.md §6, mutant 2.
#
# Implements `?view=documents`'s `chunks` field by counting rows in a MaxLimit-capped SAMPLE (order by
# c.id, globally — the bare route's own scan) instead of a true `COUNT(*) ... GROUP BY doc_id`. In
# G-LSR-b's fixture, filler-doc's 1000 rows alone consume the entire MaxLimit budget (its ids sort
# first), so doc-big and doc-small never appear in the sample at all — the exact undercount-by-omission
# 24LIB-P1 names, one level up from a simple wrong number.
set -eu

f="services/knowledge/library_scoped_reads.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "\trows, err := s.db.QueryContext(ctx,\n"
    "\t\t`SELECT doc_id, COUNT(*) FROM corpus_chunk WHERE provenance <> '' GROUP BY doc_id ORDER BY doc_id LIMIT ?`,\n"
    "\t\tMaxLimit)\n"
    "\tif err != nil {\n"
    "\t\treturn nil, fmt.Errorf(\"knowledge: document summaries: %w\", err)\n"
    "\t}\n"
    "\tdefer func() { _ = rows.Close() }()\n"
    "\n"
    "\tvar out []DocSummary\n"
    "\tfor rows.Next() {\n"
    "\t\tvar d DocSummary\n"
    "\t\tvar count intCell\n"
    "\t\tif err := rows.Scan(&d.DocID, &count); err != nil {\n"
    "\t\t\treturn nil, fmt.Errorf(\"knowledge: document summaries scan: %w\", err)\n"
    "\t\t}\n"
    "\t\td.Chunks = int(count)\n"
    "\t\tout = append(out, d)\n"
    "\t}\n"
    "\tif err := rows.Err(); err != nil {\n"
    "\t\treturn nil, err\n"
    "\t}\n"
    "\treturn out, nil\n"
)
new = (
    "\trows, err := s.db.QueryContext(ctx,\n"
    "\t\t`SELECT doc_id FROM corpus_chunk WHERE provenance <> '' ORDER BY id LIMIT ?`,\n"
    "\t\tMaxLimit)\n"
    "\tif err != nil {\n"
    "\t\treturn nil, fmt.Errorf(\"knowledge: document summaries: %w\", err)\n"
    "\t}\n"
    "\tdefer func() { _ = rows.Close() }()\n"
    "\n"
    "\tcounts := map[string]int{}\n"
    "\tfor rows.Next() {\n"
    "\t\tvar docID string\n"
    "\t\tif err := rows.Scan(&docID); err != nil {\n"
    "\t\t\treturn nil, fmt.Errorf(\"knowledge: document summaries scan: %w\", err)\n"
    "\t\t}\n"
    "\t\tcounts[docID]++\n"
    "\t}\n"
    "\tif err := rows.Err(); err != nil {\n"
    "\t\treturn nil, err\n"
    "\t}\n"
    "\tvar out []DocSummary\n"
    "\tfor docID, n := range counts {\n"
    "\t\tout = append(out, DocSummary{DocID: docID, Chunks: n})\n"
    "\t}\n"
    "\treturn out, nil\n"
)
if src.count(old) != 1:
    sys.exit("glsr-b-count-the-sample: expected exactly 1 occurrence of documentSummaries' true-aggregate body, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! grep -qF 'counts[docID]++' "${f}"; then
  echo "glsr-b-count-the-sample: capped-sample count map not present after mutation" >&2
  exit 1
fi
# A substring check on "GROUP BY doc_id" would false-positive on this file's own doc comment
# ("true `COUNT(*) ... GROUP BY doc_id`" a few lines above the function) even after a correct
# mutation — check for the exact executable aggregate query instead.
if grep -qF "SELECT doc_id, COUNT(*) FROM corpus_chunk WHERE provenance <> '' GROUP BY doc_id ORDER BY doc_id LIMIT ?" "${f}"; then
  echo "glsr-b-count-the-sample: true aggregate SQL still present — mutation did not remove it" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "glsr-b-count-the-sample: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
