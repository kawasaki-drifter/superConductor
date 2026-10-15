#!/usr/bin/env sh
# MUTANT for G-L02d (../CONTRACT.md "L0.2a"): Classify must distinguish ModelServerUnresponsive from
# Healthy when CanaryOK holds but ModelServerDown is true — the measured incident (a foreign job left a
# shared Ollama wedged for ~2h while scd's own canary stayed up).
#
# THE DEFECT: Classify collapses back to the pre-amendment behaviour, ignoring ModelServerDown entirely.
# The heal loop (and /v1/posture) would report Healthy while every answer hangs forever.
set -eu
root="$(cd "$(dirname "$0")/../../../.." && pwd)"
f="${root}/core/supervisor/supervisor.go"

before='func Classify(s Signal) Class {
	if s.CanaryOK {
		if s.ModelServerDown {
			return ModelServerUnresponsive
		}
		return Healthy
	}
	if s.ThermalPressure {
		return DegenerateByThrottle
	}
	return Down
}'

after='func Classify(s Signal) Class {
	if s.CanaryOK {
		return Healthy
	}
	if s.ThermalPressure {
		return DegenerateByThrottle
	}
	return Down
}'

if ! grep -qF 'if s.ModelServerDown {' "${f}"; then
  echo "mutant g-l02d-ignore-model-server-down: ModelServerDown branch not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

python3 - "$f" "$before" "$after" <<'PYEOF'
import sys
path, before, after = sys.argv[1], sys.argv[2], sys.argv[3]
src = open(path).read()
if before not in src:
    print("mutant g-l02d-ignore-model-server-down: exact Classify body not found — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
src = src.replace(before, after, 1)
open(path, "w").write(src)
PYEOF

if grep -qF 'if s.ModelServerDown {' "${f}"; then
  echo "mutant g-l02d-ignore-model-server-down: the ModelServerDown branch is still present — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: Classify no longer consults ModelServerDown — CanaryOK alone decides Healthy"
