#!/usr/bin/env sh
# MUTANT (g-l27-c4-fallthrough) — CONTRACT.md §5, mutant 3.
#
# Patches Resolve so an out-of-scheme machineMark falls through to check operatorMark instead of
# refusing immediately — an attacker-or-corrupt machine mark laundered by a valid operator mark
# sitting behind it, which C4 exists to forbid. TestG27c4_MachineMarkWinsOrRefuses must go RED.
set -eu

f="services/classification/classification.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "\tif machineMark != \"\" {\n"
    "\t\tif !s.Valid(machineMark) {\n"
    "\t\t\treturn \"\", ErrOutOfScheme\n"
    "\t\t}\n"
    "\t\treturn machineMark, nil\n"
    "\t}\n"
)
new = (
    "\tif machineMark != \"\" && s.Valid(machineMark) {\n"
    "\t\treturn machineMark, nil\n"
    "\t}\n"
)
if src.count(old) != 1:
    sys.exit("g-l27-c4-fallthrough: expected exactly 1 occurrence of the machineMark refusal block, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! grep -qF 'if machineMark != "" && s.Valid(machineMark) {' "${f}"; then
  echo "g-l27-c4-fallthrough: fallthrough form not present after mutation" >&2
  exit 1
fi
# Resolve itself must retain exactly 1 ErrOutOfScheme site (operatorMark's own refusal) — Max has its
# own unrelated ErrOutOfScheme return, so the count is scoped to Resolve's own body, not the whole
# file, or Max's occurrence would mask a restored (unmutated) machineMark block.
resolve_body="$(awk '/^func \(s Scheme\) Resolve\(/{flag=1} flag{print} flag && /^}/{exit}' "${f}")"
n_oos="$(printf '%s\n' "${resolve_body}" | grep -c 'return "", ErrOutOfScheme')"
if [ "${n_oos}" -ne 1 ]; then
  echo "g-l27-c4-fallthrough: expected exactly 1 remaining ErrOutOfScheme site in Resolve (operatorMark's), found ${n_oos}" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l27-c4-fallthrough: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
