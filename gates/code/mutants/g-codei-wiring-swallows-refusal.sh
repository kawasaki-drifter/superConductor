#!/usr/bin/env sh
# MUTANT (G-CODEi) — the off-enum check_id refusal is swallowed at the wiring layer; the route answers
# 200 regardless of what the real jail's allow-list decided.
#
# handleCodeCheck correctly turns runCheck's error (the allow-list refusal, services/codeagent's own
# C7 check) into a 422. The sharpest observable form of "a route gated only on the tool path would miss
# this entirely" (CONTRACT.md's own words) is the HTTP handler itself dropping that error — a real
# ship-able bug: a "simplify the handler" refactor that discards `err` and serves the zero-value result
# anyway, exactly the C7 bypass this gate exists to catch a SECOND way, independent of
# gates/L3.9's own package-level allow-list mutant (which this route does not even reach, since the
# off-enum id never gets past this handler in the unmutated code).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codei: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	resp, err := s.codeAgent.runCheck(r.Context(), req.Session, req.CheckID, req.Target)
	if err != nil {
		if errors.Is(err, errCodeTaskRunning) {
			writeCodeTaskRunningRefusal(w)
			return
		}
		if errors.Is(err, errCodeCheckRunning) {
			writeCodeCheckRunningRefusal(w)
			return
		}
		http.Error(w, "code: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, resp)
}'''
replacement = '''	resp, _ := s.codeAgent.runCheck(r.Context(), req.Session, req.CheckID, req.Target) // MUTANT g-codei: refusal error swallowed, always serves 200
	writeJSON(w, resp)
}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codei: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codei' "${target}" || { echo "g-codei: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
