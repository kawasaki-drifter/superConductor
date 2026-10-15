#!/usr/bin/env sh
# MUTANT for G-GO-pin-f (CONTRACT.md "Amendment 2026-10-14 — G-GO-pin-f"): absent an SC_GUARD_MODEL
# override, the appliance's resident guard tag must become the loadout's own guard-capability entry,
# never the hardcoded default, so GET /v1/inventory shows exactly ONE guard row, pinned_by "loadout".
#
# THE DEFECT: verbs_prod.go stops consulting the loadout manifest to choose s.guardModel, reverting to
# the pre-amendment behaviour — SC_GUARD_MODEL or the hardcoded default only. The loadout's own guard
# entry is served pinned but unused; the real resident tag (the hardcoded default) is served a second,
# unpinned row — the measured 24GUARD-P2 (f) defect, reproduced exactly.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/verbs_prod.go"

if ! grep -qF 'if e.Capability == router.Guard {' "${f}"; then
  echo "mutant g-go-pin-f-ignores-loadout-guard-entry: the loadout-consultation loop not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$f" <<'PYEOF'
import sys
path = sys.argv[1]
src = open(path).read()
anchor = (
    '\tguardModel := os.Getenv("SC_GUARD_MODEL")\n'
    '\tif guardModel == "" {\n'
    '\t\tguardModel = "llama-guard3:1b"\n'
    '\t\tfor _, e := range manifest.Entries {\n'
    '\t\t\tif e.Capability == router.Guard {\n'
    '\t\t\t\tguardModel = e.Name\n'
    '\t\t\t\tbreak\n'
    '\t\t\t}\n'
    '\t\t}\n'
    '\t}\n'
)
replacement = (
    '\tguardModel := os.Getenv("SC_GUARD_MODEL")\n'
    '\tif guardModel == "" {\n'
    '\t\tguardModel = "llama-guard3:1b"\n'
    '\t}\n'
)
if anchor not in src:
    print("mutant g-go-pin-f-ignores-loadout-guard-entry: exact guardModel resolution block not found — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
open(path, "w").write(src)
PYEOF

if grep -qF 'if e.Capability == router.Guard {' "${f}"; then
  echo "mutant g-go-pin-f-ignores-loadout-guard-entry: the loadout-consultation loop is still present — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: s.guardModel no longer consults the loadout's own guard-capability entry"
