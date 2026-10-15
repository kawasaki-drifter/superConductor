#!/usr/bin/env sh
# MUTANT (grsr-a-filter-after-cap) — CONTRACT.md §6, mutant 1.
#
# Implements the BM25 arm's DocIDs scoping as a Go-side filter applied AFTER an UNSCOPED retrieve at
# TopK, instead of the SQL WHERE ... IN (...) clause evaluated before ORDER BY/LIMIT. This reproduces
# the design doc's own named failure mode ("a post-filter on the top 8 starves the set") one layer
# down, at the wideK cut: doc-b's one chunk never survives the unscoped cut to 75 rows (G-RSR-a's own
# measured premise), so a Go-side filter over that already-capped result has nothing of doc-b's left
# to find. G-RSR-a must go RED.
set -eu

f="services/knowledge/store.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old_scope = "\tscopeClause, scopeArgs := docIDsInClause(\"c.doc_id\", q.DocIDs)\n"
new_scope = "\tscopeClause, scopeArgs := \"\", []any(nil) // MUTANT grsr-a-filter-after-cap: scoping moved below, post-cut\n"
if src.count(old_scope) != 1:
    sys.exit("grsr-a-filter-after-cap: expected exactly 1 occurrence of the scopeClause assignment, found %d" % src.count(old_scope))
src = src.replace(old_scope, new_scope, 1)

old_block = (
    "\t\tif c.Provenance == \"\" {\n"
    "\t\t\t// Unreachable given the SQL filter, but the invariant is too important to leave implicit:\n"
    "\t\t\t// a chunk with no provenance never leaves Retrieve, full stop.\n"
    "\t\t\tcontinue\n"
    "\t\t}\n"
    "\t\tout = append(out, c)\n"
    "\t}\n"
    "\tif err := rows.Err(); err != nil {\n"
    "\t\treturn nil, err\n"
    "\t}\n"
)
new_block = (
    "\t\tif c.Provenance == \"\" {\n"
    "\t\t\t// Unreachable given the SQL filter, but the invariant is too important to leave implicit:\n"
    "\t\t\t// a chunk with no provenance never leaves Retrieve, full stop.\n"
    "\t\t\tcontinue\n"
    "\t\t}\n"
    "\t\tif len(q.DocIDs) > 0 { // MUTANT grsr-a-filter-after-cap: a Go-side post-filter on the capped result\n"
    "\t\t\tscoped := false\n"
    "\t\t\tfor _, id := range q.DocIDs {\n"
    "\t\t\t\tif c.DocID == id {\n"
    "\t\t\t\t\tscoped = true\n"
    "\t\t\t\t\tbreak\n"
    "\t\t\t\t}\n"
    "\t\t\t}\n"
    "\t\t\tif !scoped {\n"
    "\t\t\t\tcontinue\n"
    "\t\t\t}\n"
    "\t\t}\n"
    "\t\tout = append(out, c)\n"
    "\t}\n"
    "\tif err := rows.Err(); err != nil {\n"
    "\t\treturn nil, err\n"
    "\t}\n"
)
if src.count(old_block) != 1:
    sys.exit("grsr-a-filter-after-cap: expected exactly 1 occurrence of the provenance/append block, found %d" % src.count(old_block))
src = src.replace(old_block, new_block, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! grep -qF 'MUTANT grsr-a-filter-after-cap' "${f}"; then
  echo "grsr-a-filter-after-cap: marker not present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "grsr-a-filter-after-cap: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
