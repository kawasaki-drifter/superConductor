#!/usr/bin/env sh
# MUTANT for G-POST-model-server-unresponsive-generate / G-POST-model-server-unresponsive-down
# (CONTRACT.md "Amendment (2026-10-14): the `model_server` field"): probeModelServer must report
# "unresponsive" whenever either half of the probe fails.
#
# THE DEFECT: probeModelServer returns "ok" unconditionally, before doing any of its own checks — the
# whole probe mechanism silently stops mattering. /v1/posture reports "ok" even while the configured
# model server is fully down or generation is wedged, which is the exact incident (2026-10-14) this
# amendment exists to surface instead of hide.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/model_server_probe.go"

if ! grep -qF 'func probeModelServer() string {' "${f}"; then
  echo "mutant g-post-model-server-always-ok: probeModelServer signature not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$f" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = "func probeModelServer() string {\n\tbudget := modelServerProbeBudget()"
replacement = "func probeModelServer() string {\n\treturn \"ok\"\n\tbudget := modelServerProbeBudget()"
src = open(path).read()
if anchor not in src:
    print("mutant g-post-model-server-always-ok: exact anchor not found — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
open(path, "w").write(src)
PYEOF

if ! grep -qF '	return "ok"' "${f}"; then
  echo "mutant g-post-model-server-always-ok: the unconditional return was not inserted — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: probeModelServer now returns \"ok\" unconditionally, before any probe runs"
