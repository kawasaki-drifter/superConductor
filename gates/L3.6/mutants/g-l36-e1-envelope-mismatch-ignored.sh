#!/usr/bin/env sh
# MUTANT (g-l36-e1-envelope-mismatch-ignored) — CONTRACT.md §2: "Grant.Payload == []byte(e.ID) (E1,
# bound to THIS envelope)".
#
# Patches Shell.authorize to drop the envelope-binding check — a grant validly signed for envelope A
# then authorises exporting ANY envelope, not just A. Without this, one confirmed export "spends" its
# signature across every report in the store (the exact replay TestG36E1_GrantBoundToADifferentEnvelope
# Refused's docstring names).
# TestG36E1_GrantBoundToADifferentEnvelopeRefused must go RED.
set -eu

f="services/export/export.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "\tif string(c.Grant.Payload) != e.ID {\n"
    "\t\treturn ErrEnvelopeMismatch\n"
    "\t}\n"
    "\treturn nil\n"
    "}\n"
)
new = (
    "\treturn nil\n"
    "}\n"
)
if src.count(old) != 1:
    sys.exit("g-l36-e1-envelope-mismatch-ignored: expected exactly 1 occurrence of the envelope-binding block, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if grep -qF 'return ErrEnvelopeMismatch' "${f}"; then
  echo "g-l36-e1-envelope-mismatch-ignored: envelope-binding check still present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l36-e1-envelope-mismatch-ignored: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
