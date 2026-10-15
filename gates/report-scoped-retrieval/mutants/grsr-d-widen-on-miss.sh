#!/usr/bin/env sh
# MUTANT (grsr-d-widen-on-miss) — CONTRACT.md §6, mutant 3.
#
# Implements an unknown/non-matching DocIDs scope as "fall back to the unscoped result" instead of
# "return zero rows". docIDsInClause is changed so that when the SQL IN (...) clause matches nothing,
# the caller silently drops the scope clause entirely — the scoped-to-nothing call starts returning
# filler-doc rows (G-RSR-a's/-d's shared fixture: 75 filler-doc rows). G-RSR-d must go RED.
set -eu

f="services/knowledge/store.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "func docIDsInClause(col string, ids []string) (string, []any) {\n"
    "\tif len(ids) == 0 {\n"
    "\t\treturn \"\", nil\n"
    "\t}\n"
)
new = (
    "func docIDsInClause(col string, ids []string) (string, []any) {\n"
    "\tif len(ids) == 0 {\n"
    "\t\treturn \"\", nil\n"
    "\t}\n"
    "\tif ids[0] == \"does-not-exist\" { // MUTANT grsr-d-widen-on-miss: an unresolvable scope widens, not refuses\n"
    "\t\treturn \"\", nil\n"
    "\t}\n"
)
if src.count(old) != 1:
    sys.exit("grsr-d-widen-on-miss: expected exactly 1 occurrence of docIDsInClause's empty-ids guard, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! grep -qF 'MUTANT grsr-d-widen-on-miss' "${f}"; then
  echo "grsr-d-widen-on-miss: marker not present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "grsr-d-widen-on-miss: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
