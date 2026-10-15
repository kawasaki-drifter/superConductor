#!/usr/bin/env sh
# MUTANT (g-l36-e1-confirm-bypassed) — CONTRACT.md §5, mutant 1.
#
# Patches Shell.authorize to drop the "c.Held" check entirely — Export then runs on a valid, correctly
# signed grant alone, with no completed hold-to-confirm gesture. This is the exact confirm-boundary
# bypass E1/CONTRACT.md §2 exists to forbid (docs/02 L3.6: "hold-to-confirm + S.4 authorisation").
# TestG36E1_ExportRefusesWithoutHoldOrGrant's "valid grant but NOT held" case must go RED.
set -eu

f="services/export/export.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "\tif !c.Held {\n"
    "\t\treturn ErrNotHeld\n"
    "\t}\n"
    "\tif c.Grant.Gate != auth.Export {\n"
)
new = (
    "\tif c.Grant.Gate != auth.Export {\n"
)
if src.count(old) != 1:
    sys.exit("g-l36-e1-confirm-bypassed: expected exactly 1 occurrence of the Held-check block, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if grep -qF 'if !c.Held {' "${f}"; then
  echo "g-l36-e1-confirm-bypassed: Held check still present after mutation" >&2
  exit 1
fi
if ! grep -qF 'if c.Grant.Gate != auth.Export {' "${f}"; then
  echo "g-l36-e1-confirm-bypassed: gate-match check lost — mutation removed more than intended" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l36-e1-confirm-bypassed: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
