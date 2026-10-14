#!/usr/bin/env sh
# MUTANT for G-L02f (../CONTRACT.md "L0.2a", precedence): ModelServerDown must be consulted ONLY when
# CanaryOK holds — once the canary has already failed, the pre-existing throttle/down classification
# governs, undisturbed.
#
# THE DEFECT: Classify checks ModelServerDown FIRST, unconditionally, before CanaryOK. An ordinary
# throttle (CanaryOK=false, ThermalPressure=true) that happens to coincide with a wedged model server is
# routed to ModelServerUnresponsive instead of DegenerateByThrottle — silently defeating the L0.2
# throttle/restart prohibition this new class must never touch.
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
	if s.ModelServerDown {
		return ModelServerUnresponsive
	}
	if s.CanaryOK {
		return Healthy
	}
	if s.ThermalPressure {
		return DegenerateByThrottle
	}
	return Down
}'

python3 - "$f" "$before" "$after" <<'PYEOF'
import sys
path, before, after = sys.argv[1], sys.argv[2], sys.argv[3]
src = open(path).read()
if before not in src:
    print("mutant g-l02f-model-server-down-checked-before-canary: exact Classify body not found — the mutant misread the source", file=sys.stderr)
    sys.exit(1)
src = src.replace(before, after, 1)
open(path, "w").write(src)
PYEOF

python3 - "$f" <<'PYEOF'
import sys
path = sys.argv[1]
src = open(path).read()
want = "func Classify(s Signal) Class {\n\tif s.ModelServerDown {\n\t\treturn ModelServerUnresponsive\n\t}\n\tif s.CanaryOK {\n\t\treturn Healthy\n\t}"
if want not in src:
    print("mutant g-l02f-model-server-down-checked-before-canary: the reordered body was not written — the mutation did not apply", file=sys.stderr)
    sys.exit(1)
PYEOF

echo "mutant applied: Classify now checks ModelServerDown before CanaryOK, unconditionally"
