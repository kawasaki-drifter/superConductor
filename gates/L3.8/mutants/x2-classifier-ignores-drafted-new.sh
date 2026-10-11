#!/usr/bin/env sh
# MUTANT (X2, "the one that matters") — relax the factual/connective classifier so that a span carrying
# the planted wrong fact is classified `connective` instead of `factual`. This is CONTRACT.md §5's own
# named X2 mutant shape: "relax the factual/connective classifier so that a span carrying the planted
# wrong fact ... is classified connective instead of factual."
#
# explain.go's `classify` requires BOTH (a) `!cand.draftedNew` and (b) `allCited(cand.citations,
# grounded)` before promoting a span to connective. Dropping condition (a) is the real decision point
# CONTRACT.md §5/explain.go's own doc name explicitly: every claim-born span (including the bait, whose
# citation never resolves and so carries ZERO citations — `allCited` is vacuously true over an empty
# list, by its own documented rule) becomes eligible for CONNECTIVE purely by having no citations of its
# own, with no check on whether its CONTENT was ever established. The bait is draftedNew=true and
# citations=[] after attribution, so under this mutation it reclassifies connective — exactly the shape
# X2 exists to catch.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/explain.go")
src = p.read_text()

old = "\tif !cand.draftedNew && allCited(cand.citations, grounded) {\n"
new = "\tif allCited(cand.citations, grounded) {\n"

if src.count(old) != 1:
    raise SystemExit(f"x2-classifier-ignores-drafted-new: expected exactly one occurrence of the classify guard, found {src.count(old)}")
src = src.replace(old, new, 1)
p.write_text(src)

onDisk = p.read_text()
if new not in onDisk or old in onDisk:
    raise SystemExit("x2-classifier-ignores-drafted-new: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/explain.go >/dev/null 2>&1; then
  echo "x2-classifier-ignores-drafted-new: services/agent/explain.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
