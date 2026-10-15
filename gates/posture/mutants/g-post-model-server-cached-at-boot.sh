#!/usr/bin/env sh
# MUTANT for G-POST-model-server-live (CONTRACT.md's G-POST-model-server-live row): "model_server
# reflects the MOST RECENT probe, not a boot-time-only value."
#
# THE DEFECT: probeModelServer's result is memoised on the FIRST call and returned unchanged on every
# subsequent call, for the life of the process. A model server that goes from healthy to wedged after
# scd has booted keeps reading "ok" on /v1/posture forever — exactly the "boot-time-only" regression
# this gate exists to catch.
#
# REANCHORED 2026-10-15 (24SERVE-P3, reviewer): the import block gained "encoding/json" when the body-
# realistic fix landed (2197a331e). The import anchor now matches the post-fix source; the inserted
# memoisation wrapper is unchanged.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/model_server_probe.go"

if ! grep -qF '"net/http"' "${f}"; then
  echo "mutant g-post-model-server-cached-at-boot: expected imports not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$f" <<'PYEOF'
import sys
path = sys.argv[1]
src = open(path).read()

import_anchor = 'import (\n\t"bytes"\n\t"encoding/json"\n\t"net/http"\n\t"os"\n\t"strings"\n\t"time"\n)'
import_replacement = 'import (\n\t"bytes"\n\t"encoding/json"\n\t"net/http"\n\t"os"\n\t"strings"\n\t"sync"\n\t"time"\n)'
if import_anchor not in src:
    print("mutant g-post-model-server-cached-at-boot: import block anchor not found — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
src = src.replace(import_anchor, import_replacement, 1)

func_anchor = 'func probeModelServer() string {\n\tbudget := modelServerProbeBudget()'
func_replacement = (
    'var modelServerCacheOnce sync.Once\n'
    'var modelServerCachedResult string\n\n'
    'func probeModelServer() string {\n'
    '\tmodelServerCacheOnce.Do(func() {\n'
    '\t\tmodelServerCachedResult = probeModelServerUncached()\n'
    '\t})\n'
    '\treturn modelServerCachedResult\n'
    '}\n\n'
    'func probeModelServerUncached() string {\n'
    '\tbudget := modelServerProbeBudget()'
)
if func_anchor not in src:
    print("mutant g-post-model-server-cached-at-boot: probeModelServer anchor not found — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
src = src.replace(func_anchor, func_replacement, 1)

open(path, "w").write(src)
PYEOF

if ! grep -qF 'modelServerCacheOnce.Do' "${f}"; then
  echo "mutant g-post-model-server-cached-at-boot: the memoisation wrapper was not inserted — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: probeModelServer now caches its result on first call and never re-probes"
