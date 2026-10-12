#!/usr/bin/env sh
# MUTANT (g-l36-e3-unknown-dropped) — CONTRACT.md §5's named E3 mutant, against the real renderer.
#
# The exact laundering docs/02 names this unit's bait against: an UNKNOWN line survives into the signed
# sidecar (the machine truth) but is omitted from the PDF (the human-read document) — a reader of the PDF
# alone would never see that a claim had no citation. Patches buildSidecar to skip appending an UNKNOWN
# line's body/PDF-content rows while leaving it in sc.Lines (the sidecar) untouched.
# TestG36E3E4E6E9_RealRendererSatisfiesTheContract must go RED.
set -eu

f="services/export/render.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "\t\tbody = append(body, fmt.Sprintf(\"LINE class=%s unknown=%v mark=%s text=%q\", c.Class, unknown, mark, c.Text))\n"
    "\t\tif len(c.Citations) > 0 {\n"
    "\t\t\tbody = append(body, fmt.Sprintf(\"  cited=%s\", strings.Join(c.Citations, \",\")))\n"
    "\t\t}\n"
)
new = (
    "\t\tif !unknown {\n"
    "\t\t\tbody = append(body, fmt.Sprintf(\"LINE class=%s unknown=%v mark=%s text=%q\", c.Class, unknown, mark, c.Text))\n"
    "\t\t\tif len(c.Citations) > 0 {\n"
    "\t\t\t\tbody = append(body, fmt.Sprintf(\"  cited=%s\", strings.Join(c.Citations, \",\")))\n"
    "\t\t\t}\n"
    "\t\t}\n"
)
if src.count(old) != 1:
    sys.exit("g-l36-e3-unknown-dropped: expected exactly 1 occurrence of the unconditional body-append block, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! grep -qF 'if !unknown {' "${f}"; then
  echo "g-l36-e3-unknown-dropped: the unknown-skipping guard is not present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l36-e3-unknown-dropped: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
