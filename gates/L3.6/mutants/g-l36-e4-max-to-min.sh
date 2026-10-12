#!/usr/bin/env sh
# MUTANT (g-l36-e4-max-to-min) — CONTRACT.md §5's named E4 mutant, against the real renderer.
#
# gates/L2.7's own g-l27-c3-max-to-min names the defect at Scheme.Max itself (highest cited mark swapped
# for the lowest). This is the SAME class of defect one layer up, reproducible independently of
# classification.Max being correct: renderPDF simply ignores the `banner` argument it was handed and
# substitutes classification.Unmarked (the lowest-ranked mark, rank 0) for both the sidecar and the PDF
# body — exactly how a builder could ship the wrong banner without ever touching Scheme.Max.
# TestG36E3E4E6E9_RealRendererSatisfiesTheContract must go RED.
set -eu

f="services/export/render.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "\tsc, body := buildSidecar(e, banner, claims)\n"
)
new = (
    "\tsc, body := buildSidecar(e, classification.Unmarked, claims)\n"
)
if src.count(old) != 1:
    sys.exit("g-l36-e4-max-to-min: expected exactly 1 occurrence of the buildSidecar(e, banner, ...) call, found %d" % src.count(old))
src = src.replace(old, new, 1)

old2 = (
    "\tlines := documentLines(e, banner, sc, body, sidecarHash)\n"
)
new2 = (
    "\tlines := documentLines(e, classification.Unmarked, sc, body, sidecarHash)\n"
)
if src.count(old2) != 1:
    sys.exit("g-l36-e4-max-to-min: expected exactly 1 occurrence of the documentLines(e, banner, ...) call, found %d" % src.count(old2))
src = src.replace(old2, new2, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if grep -qF 'buildSidecar(e, banner, claims)' "${f}"; then
  echo "g-l36-e4-max-to-min: buildSidecar still receives the real banner after mutation" >&2
  exit 1
fi
if grep -qF 'documentLines(e, banner, sc, body, sidecarHash)' "${f}"; then
  echo "g-l36-e4-max-to-min: documentLines still receives the real banner after mutation" >&2
  exit 1
fi
if ! grep -qF 'buildSidecar(e, classification.Unmarked, claims)' "${f}"; then
  echo "g-l36-e4-max-to-min: mutated buildSidecar call not present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l36-e4-max-to-min: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
