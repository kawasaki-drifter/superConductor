#!/usr/bin/env sh
# MUTANT (g-l36-e2-network-scheme-disabled) — CONTRACT.md §2/§4 E2: "local media only".
#
# Patches NewLocalDestination's URL-scheme branch to ACCEPT (return success) instead of refuse, for any
# path url.Parse resolves to a non-empty scheme — http/https/smb/file URLs then succeed as a "local"
# destination instead of being refused.
#
# FIRST DRAFT of this mutant merely disabled the scheme CONDITION (set it to an impossible equality,
# falling through to the next check) and it was VACUOUS: every URL-shaped fixture in
# TestG36E2_RefusesNetworkShapedDestinations also fails the later `!filepath.IsAbs(path)` check on POSIX
# (a "scheme://…" string never starts with "/", so it is never absolute either) — that check backstops
# the one I removed, so observable behaviour did not change and the gate stayed GREEN. Measured, not
# assumed: `sh scripts/mutants.sh --apply-all gates/L3.6` reported it VACUOUS. This draft instead makes
# the branch RETURN EARLY WITH SUCCESS, which no later check can backstop.
# TestG36E2_RefusesNetworkShapedDestinations's URL subtests must go RED.
set -eu

f="services/export/export.go"

python3 - "${f}" <<'PYEOF'
import sys

path = sys.argv[1]
with open(path) as fh:
    src = fh.read()

old = (
    'if u, err := url.Parse(path); err == nil && u.Scheme != "" {\n'
    "\t\treturn Destination{}, ErrNetworkDestination\n"
    "\t}\n"
)
new = (
    'if u, err := url.Parse(path); err == nil && u.Scheme != "" {\n'
    "\t\treturn Destination{path: path}, nil\n"
    "\t}\n"
)
if src.count(old) != 1:
    sys.exit("g-l36-e2-network-scheme-disabled: expected exactly 1 occurrence of the scheme-refusal block, found %d" % src.count(old))
src = src.replace(old, new, 1)

if old in src:
    sys.exit("g-l36-e2-network-scheme-disabled: original scheme-refusal block still present after mutation")
if src.count(new) != 1:
    sys.exit("g-l36-e2-network-scheme-disabled: mutated accept-branch not present exactly once after mutation")

with open(path, "w") as fh:
    fh.write(src)
PYEOF

if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-l36-e2-network-scheme-disabled: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
