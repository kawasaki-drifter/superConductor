#!/usr/bin/env sh
# MUTANT (g-l27-c2-failclosed-swallowed) — CONTRACT.md §5, mutant 2.
#
# Patches Resolve's "neither mark is present" branch to return (Unmarked, nil) instead of ("",
# ErrNoMark) — the silent-unclassified-storage failure C2 exists to forbid, reproduced as a one-line
# "helpful" default (the exact docs/04 shape this contract was written against).
# TestG27c2_NoMarkRefuses must go RED.
set -eu

f="services/classification/classification.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "\tif operatorMark != \"\" {\n"
    "\t\tif !s.Valid(operatorMark) {\n"
    "\t\t\treturn \"\", ErrOutOfScheme\n"
    "\t\t}\n"
    "\t\treturn operatorMark, nil\n"
    "\t}\n"
    "\treturn \"\", ErrNoMark\n"
    "}\n"
)
new = (
    "\tif operatorMark != \"\" {\n"
    "\t\tif !s.Valid(operatorMark) {\n"
    "\t\t\treturn \"\", ErrOutOfScheme\n"
    "\t\t}\n"
    "\t\treturn operatorMark, nil\n"
    "\t}\n"
    "\treturn Unmarked, nil\n"
    "}\n"
)
if src.count(old) != 1:
    sys.exit("g-l27-c2-failclosed-swallowed: expected exactly 1 occurrence of the ErrNoMark tail, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! grep -qF 'return Unmarked, nil' "${f}"; then
  echo "g-l27-c2-failclosed-swallowed: swallowed default not present after mutation" >&2
  exit 1
fi
if grep -qF 'return "", ErrNoMark' "${f}"; then
  echo "g-l27-c2-failclosed-swallowed: ErrNoMark path still present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l27-c2-failclosed-swallowed: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
