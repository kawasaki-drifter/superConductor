#!/usr/bin/env sh
# MUTANT (g-l27-c3-max-to-min) — CONTRACT.md §5, mutant 1. docs/02 L2.7's own named mutant: "swap
# max→min RED".
#
# Patches Scheme.Max to select the LOWEST-ranked member of ms instead of the highest: the loop's
# comparison flips from "> best" to "< best" and the starting bound flips from -1 (below every real
# rank) to len(s.Levels)+1 (above every real rank), so an unguarded minimum search replaces the
# maximum search. TestG27c3_MaxIsMonotone (and any other G-L27-c3 case calling Max with more than one
# distinct rank present) must go RED — this is the one correctness condition CONTRACT.md flags as "a
# reviewer could silently get backwards while writing the gate itself."
set -eu

f="services/classification/classification.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "\tbest := -1\n"
    "\tvar bestMark Mark\n"
    "\tfor _, m := range ms {\n"
    "\t\tr := s.rank(m)\n"
    "\t\tif r < 0 {\n"
    "\t\t\treturn \"\", ErrOutOfScheme\n"
    "\t\t}\n"
    "\t\tif r > best {\n"
    "\t\t\tbest = r\n"
    "\t\t\tbestMark = m\n"
    "\t\t}\n"
    "\t}\n"
    "\treturn bestMark, nil\n"
)
new = (
    "\tbest := len(s.Levels) + 1\n"
    "\tvar bestMark Mark\n"
    "\tfor _, m := range ms {\n"
    "\t\tr := s.rank(m)\n"
    "\t\tif r < 0 {\n"
    "\t\t\treturn \"\", ErrOutOfScheme\n"
    "\t\t}\n"
    "\t\tif r < best {\n"
    "\t\t\tbest = r\n"
    "\t\t\tbestMark = m\n"
    "\t\t}\n"
    "\t}\n"
    "\treturn bestMark, nil\n"
)
if src.count(old) != 1:
    sys.exit("g-l27-c3-max-to-min: expected exactly 1 occurrence of Max's max-search block, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! grep -qF 'best := len(s.Levels) + 1' "${f}"; then
  echo "g-l27-c3-max-to-min: min-search bound not present after mutation" >&2
  exit 1
fi
if ! grep -qF 'if r < best {' "${f}"; then
  echo "g-l27-c3-max-to-min: min-search comparison not present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l27-c3-max-to-min: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
