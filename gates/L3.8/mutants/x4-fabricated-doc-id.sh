#!/usr/bin/env sh
# MUTANT (X4) — resolve a span's citation doc_id to an arbitrary, never-served id rather than the one
# actually cited. CONTRACT.md §5's own named X4 mutant shape: "resolve a span's citation doc_id from an
# arbitrary/first-available chunk rather than the one actually cited (the G-WALR-a-sibling
# 'fabricated-doc-id' mutant shape, restated at span granularity)."
#
# Targets cmd/scd/verbs.go's toWireSpans, the ONE place a span's citation doc_id is resolved from
# infoByID (the ask-time, admitted-set resolution X4's gate exists to hold honest). Hardcoding a
# plausible-looking but never-seeded id means the resolved doc_id can never appear among the real
# GET /v1/library rows D-28's seeding put there — X4's cross-check has exactly one way to notice this,
# and it is the thing this mutant breaks.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("cmd/scd/verbs.go")
src = p.read_text()

old = ("func toWireSpans(spans []agent.Span, infoByID map[string]citationInfo) []wireSpan {\n"
       "\tout := make([]wireSpan, len(spans))\n"
       "\tfor i, s := range spans {\n"
       "\t\tcites := make([]wireCitation, len(s.Citations))\n"
       "\t\tfor j, id := range s.Citations {\n"
       "\t\t\twc := wireCitation{ChunkID: id}\n"
       "\t\t\tif info, ok := infoByID[id]; ok {\n"
       "\t\t\t\twc.DocID = info.DocID\n")
new = old.replace("wc.DocID = info.DocID", 'wc.DocID = "doc-fabricated-9999-never-served"')

if src.count(old) != 1:
    raise SystemExit(f"x4-fabricated-doc-id: expected exactly one occurrence of the toWireSpans anchor, found {src.count(old)}")
src = src.replace(old, new, 1)
p.write_text(src)

onDisk = p.read_text()
if "doc-fabricated-9999-never-served" not in onDisk:
    raise SystemExit("x4-fabricated-doc-id: mutation did not persist to disk")
PY

if ! gofmt -e cmd/scd/verbs.go >/dev/null 2>&1; then
  echo "x4-fabricated-doc-id: cmd/scd/verbs.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
