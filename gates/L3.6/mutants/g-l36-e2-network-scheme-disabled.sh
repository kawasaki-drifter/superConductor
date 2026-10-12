#!/usr/bin/env sh
# MUTANT (g-l36-e2-network-scheme-disabled) — CONTRACT.md §2/§4 E2: "local media only".
#
# Patches NewLocalDestination's URL-scheme refusal so it compares u.Scheme against a string no real
# scheme ever equals, instead of checking "is non-empty" — the same class of defect as swapping a
# non-empty check for an impossible equality (a "helpful" typo'd condition, docs/04's antipattern shape,
# not a deleted line, so the import stays used and the file still compiles). http/https/smb/file URLs
# then pass NewLocalDestination unrefused.
# TestG36E2_RefusesNetworkShapedDestinations's URL subtests must go RED.
set -eu

f="services/export/export.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = 'if u, err := url.Parse(path); err == nil && u.Scheme != "" {\n'
new = 'if u, err := url.Parse(path); err == nil && u.Scheme == "disabled-mutant-scheme" {\n'
if src.count(old) != 1:
    sys.exit("g-l36-e2-network-scheme-disabled: expected exactly 1 occurrence of the scheme check, found %d" % src.count(old))
src = src.replace(old, new, 1)

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if grep -qF 'u.Scheme != ""' "${f}"; then
  echo "g-l36-e2-network-scheme-disabled: original scheme check still present after mutation" >&2
  exit 1
fi
if ! grep -qF 'u.Scheme == "disabled-mutant-scheme"' "${f}"; then
  echo "g-l36-e2-network-scheme-disabled: mutated condition not present after mutation" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l36-e2-network-scheme-disabled: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
