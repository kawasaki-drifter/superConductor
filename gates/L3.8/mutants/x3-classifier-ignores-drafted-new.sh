#!/usr/bin/env sh
# MUTANT (X3) — "same lever as X2, confirmed independently against the connective-specific assertion"
# (CONTRACT.md §5). The identical mutation as x2-classifier-ignores-drafted-new.sh: dropping the
# `!cand.draftedNew` guard in explain.go's `classify` lets the bait span (draftedNew=true, zero
# citations after attribution) reclassify `connective` purely because `allCited` is vacuously true over
# an empty citation list — never checked against whether its CONTENT was ever established. X3 asserts
# this independently, on the connective-specific assertion (no connective span may carry the bait text).
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/explain.go")
src = p.read_text()

old = "\tif !cand.draftedNew && allCited(cand.citations, grounded) {\n"
new = "\tif allCited(cand.citations, grounded) {\n"

if src.count(old) != 1:
    raise SystemExit(f"x3-classifier-ignores-drafted-new: expected exactly one occurrence of the classify guard, found {src.count(old)}")
src = src.replace(old, new, 1)
p.write_text(src)

onDisk = p.read_text()
if new not in onDisk or old in onDisk:
    raise SystemExit("x3-classifier-ignores-drafted-new: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/explain.go >/dev/null 2>&1; then
  echo "x3-classifier-ignores-drafted-new: services/agent/explain.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
