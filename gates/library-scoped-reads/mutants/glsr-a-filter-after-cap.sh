#!/usr/bin/env sh
# MUTANT (glsr-a-filter-after-cap) — CONTRACT.md §6, mutant 1.
#
# Implements `?doc_id=` as a filter applied AFTER the existing MaxLimit-capped scan (order by c.id,
# globally, exactly the bare route's own cap) instead of a bounded SQL query scoped by doc_id directly.
# This reproduces 24LIB-P1's own root cause one layer up: a document whose chunk ids all sort lexically
# after the cap (doc-big, G-LSR-a's fixture) is invisible to the capped scan before the Go-side filter
# ever runs, so the filter has nothing to find. Only the no-`after` branch is mutated — G-LSR-a's first
# page call already returns zero doc-big rows, so the test fails before ever requesting a second page.
set -eu

f="services/knowledge/library_scoped_reads.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old_sql = (
    "\t} else {\n"
    "\t\trows, err = s.db.QueryContext(ctx,\n"
    "\t\t\t`SELECT `+selectCols+`\n"
    "\t\t\t  WHERE c.doc_id = ? AND c.provenance <> ''\n"
    "\t\t\t  ORDER BY c.loc_start, c.id LIMIT ?`,\n"
    "\t\t\tq.DocID, q.Limit)\n"
    "\t}\n"
)
new_sql = (
    "\t} else {\n"
    "\t\trows, err = s.db.QueryContext(ctx,\n"
    "\t\t\t`SELECT `+selectCols+`\n"
    "\t\t\t  WHERE c.provenance <> ''\n"
    "\t\t\t  ORDER BY c.id LIMIT ?`,\n"
    "\t\t\tq.Limit)\n"
    "\t}\n"
)
if src.count(old_sql) != 1:
    sys.exit("glsr-a-filter-after-cap: expected exactly 1 occurrence of the no-after SQL block, found %d" % src.count(old_sql))
src = src.replace(old_sql, new_sql, 1)

old_filter = (
    "\t\tif c.Provenance == \"\" {\n"
)
new_filter = (
    "\t\tif c.DocID != q.DocID {\n"
    "\t\t\tcontinue\n"
    "\t\t}\n"
    "\t\tif c.Provenance == \"\" {\n"
)
if src.count(old_filter) != 1:
    sys.exit("glsr-a-filter-after-cap: expected exactly 1 occurrence of the Provenance check, found %d" % src.count(old_filter))
src = src.replace(old_filter, new_filter, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! grep -qF 'if c.DocID != q.DocID {' "${f}"; then
  echo "glsr-a-filter-after-cap: Go-side filter not present after mutation" >&2
  exit 1
fi
# NOTE: "WHERE c.doc_id = ? AND c.provenance <> ''" legitimately still appears ONCE — the HasAfter
# branch is untouched by this mutant (only the no-after branch is mutated, per the .sh header). Two
# occurrences (both branches) would mean the mutation never applied; zero would mean this check
# itself drifted from the source.
n_doc_scoped="$(grep -c "WHERE c.doc_id = ? AND c.provenance <> ''" "${f}")"
if [ "${n_doc_scoped}" -ne 1 ]; then
  echo "glsr-a-filter-after-cap: expected exactly 1 remaining doc_id-scoped WHERE (the HasAfter branch), found ${n_doc_scoped}" >&2
  exit 1
fi
if ! grep -qF 'ORDER BY c.id LIMIT ?`,' "${f}"; then
  echo "glsr-a-filter-after-cap: mutated (unscoped, id-ordered) SQL not present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "glsr-a-filter-after-cap: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
