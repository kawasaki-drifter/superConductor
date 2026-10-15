#!/usr/bin/env sh
# MUTANT (grsr-b-filter-after-cap) — CONTRACT.md §6, mutant 2.
#
# Implements RetrieveDenseScoped's docIDs scoping as a Go-side filter applied AFTER the score/sort/topK
# cut, instead of the SQL WHERE ... IN (...) clause evaluated before candidates are scored at all.
# doc-b's one chunk ranks 76th of 76 by cosine (G-RSR-b's own measured premise) and is cut by the
# unscoped topK=75 before the post-filter ever sees it. G-RSR-b must go RED.
set -eu

f="services/knowledge/dense.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old_scope = "\tscopeClause, scopeArgs := docIDsInClause(\"c.doc_id\", docIDs)\n"
new_scope = "\tscopeClause, scopeArgs := \"\", []any(nil) // MUTANT grsr-b-filter-after-cap: scoping moved below, post-cut\n"
if src.count(old_scope) != 1:
    sys.exit("grsr-b-filter-after-cap: expected exactly 1 occurrence of the scopeClause assignment, found %d" % src.count(old_scope))
src = src.replace(old_scope, new_scope, 1)

# RetrieveDense's unscoped arm (retrieveDense) has a byte-identical cut/out-build block — isolate
# retrieveDenseScoped's OWN function body (it is the last function before unpackFloat32LE) so the
# mutation lands only in the scoped arm, never in the unrelated unscoped sibling.
func_start = src.index("func (s *Store) retrieveDenseScoped(")
func_end = src.index("\nfunc unpackFloat32LE(")
head, body, tail = src[:func_start], src[func_start:func_end], src[func_end:]

old_cut = (
    "\tif len(candidates) > topK {\n"
    "\t\tcandidates = candidates[:topK]\n"
    "\t}\n"
    "\n"
    "\tout := make([]Chunk, len(candidates))\n"
    "\tfor i, cs := range candidates {\n"
    "\t\tout[i] = cs.c\n"
    "\t}\n"
)
new_cut = (
    "\tif len(candidates) > topK {\n"
    "\t\tcandidates = candidates[:topK]\n"
    "\t}\n"
    "\n"
    "\tout := make([]Chunk, 0, len(candidates)) // MUTANT grsr-b-filter-after-cap: scope filter after the cut\n"
    "\tfor _, cs := range candidates {\n"
    "\t\tif len(docIDs) > 0 {\n"
    "\t\t\tscoped := false\n"
    "\t\t\tfor _, id := range docIDs {\n"
    "\t\t\t\tif cs.c.DocID == id {\n"
    "\t\t\t\t\tscoped = true\n"
    "\t\t\t\t\tbreak\n"
    "\t\t\t\t}\n"
    "\t\t\t}\n"
    "\t\t\tif !scoped {\n"
    "\t\t\t\tcontinue\n"
    "\t\t\t}\n"
    "\t\t}\n"
    "\t\tout = append(out, cs.c)\n"
    "\t}\n"
)
if body.count(old_cut) != 1:
    sys.exit("grsr-b-filter-after-cap: expected exactly 1 occurrence of the topK-cut/out-build block "
              "inside retrieveDenseScoped, found %d" % body.count(old_cut))
body = body.replace(old_cut, new_cut, 1)
src = head + body + tail

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! grep -qF 'MUTANT grsr-b-filter-after-cap' "${f}"; then
  echo "grsr-b-filter-after-cap: marker not present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "grsr-b-filter-after-cap: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
