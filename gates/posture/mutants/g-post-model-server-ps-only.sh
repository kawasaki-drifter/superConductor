#!/usr/bin/env sh
# MUTANT for G-POST-model-server-unresponsive-generate (CONTRACT.md's own named regression, verbatim):
# "a probe that checks only /api/ps passes this exact incident and is the regression this gate exists to
# catch."
#
# THE DEFECT: probeModelServer returns "ok" as soon as /api/ps succeeds, never attempting /api/generate.
# The measured incident (2026-10-14: the model server itself was up while generation alone was wedged)
# reads as "ok" again.
#
# REANCHORED 2026-10-15 (24SERVE-P3, reviewer): the statement right after the /api/ps status check
# changed from "genReq, err := http.NewRequest(...)" to "genBody, err := json.Marshal(...)" when the
# body-realistic fix landed (2197a331e) — genReq is built one statement later now. The anchor targets
# "genBody" in its place; the inserted early return is unchanged.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/model_server_probe.go"

if ! grep -qF 'psResp.StatusCode != http.StatusOK' "${f}"; then
  echo "mutant g-post-model-server-ps-only: the /api/ps status check not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$f" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\tif psResp.StatusCode != http.StatusOK {\n\t\treturn "unresponsive"\n\t}\n\n\tgenBody'
replacement = '\tif psResp.StatusCode != http.StatusOK {\n\t\treturn "unresponsive"\n\t}\n\treturn "ok"\n\n\tgenBody'
src = open(path).read()
if anchor not in src:
    print("mutant g-post-model-server-ps-only: exact anchor not found — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
open(path, "w").write(src)
PYEOF

if ! grep -qF '	return "ok"' "${f}"; then
  echo "mutant g-post-model-server-ps-only: the early return was not inserted — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: probeModelServer now returns \"ok\" right after /api/ps succeeds, never attempting /api/generate"
