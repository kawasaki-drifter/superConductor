#!/usr/bin/env sh
# MUTANT (g-l36-e5-gatecheck-skipped) — CONTRACT.md §2/§4 E5: domain-separated gate, same S.4 pattern
# gates/operator's G-OP-c already proves for Zeroize/OpAccess, reused here for a THIRD gate.
#
# Patches Shell.authorize to drop the "c.Grant.Gate != auth.Export" check — a grant validly signed for
# Zeroize or OpAccess then authorises Export too, exactly the cross-gate replay S.4's v1 defect was, one
# domain over.
# TestG36E5_CrossGateGrantRefused must go RED.
set -eu

f="services/export/export.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    "\tif c.Grant.Gate != auth.Export {\n"
    "\t\treturn auth.ErrBadSignature\n"
    "\t}\n"
    "\tif err := auth.Verify(s.operatorPub, c.Grant, c.Sig); err != nil {\n"
)
new = (
    "\tif err := auth.Verify(s.operatorPub, c.Grant, c.Sig); err != nil {\n"
)
if src.count(old) != 1:
    sys.exit("g-l36-e5-gatecheck-skipped: expected exactly 1 occurrence of the gate-match block, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if grep -qF 'if c.Grant.Gate != auth.Export {' "${f}"; then
  echo "g-l36-e5-gatecheck-skipped: gate-match check still present after mutation" >&2
  exit 1
fi
if ! grep -qF 'if err := auth.Verify(s.operatorPub, c.Grant, c.Sig); err != nil {' "${f}"; then
  echo "g-l36-e5-gatecheck-skipped: Verify call lost — mutation removed more than intended" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l36-e5-gatecheck-skipped: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
