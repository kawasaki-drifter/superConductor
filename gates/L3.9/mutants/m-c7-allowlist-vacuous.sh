#!/usr/bin/env sh
# MUTANT (m-c7-allowlist-vacuous) — the allow-list must be a SECOND, independent line, checked
# against the map — not re-derived from the switch that recognizes an id (docs/04 #9, verbatim:
# "an allow-list tested only against an id ABSENT from the recognized set").
#
# Two changes, together: (1) wrapperFor's switch gains a case for CheckID("python.eval") — the
# shape of "a check id got recognized by the builder but the allow-list map was never updated" —
# and (2) RunCheck's allow-list gate stops reading checkAllowList and instead asks wrapperFor
# itself whether the id is recognized. Once those compose, "python.eval" is recognized by the
# switch, so the allow-list "check" waves it through and its script RUNS — exactly what
# TestGL39C7e_OffListCheckIDRefusedBeforeExecution exists to catch.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/L3.9/mutants/m-c7-allowlist-vacuous.sh   (livegate)
set -eu

target=services/codeagent/check.go
if [ ! -f "${target}" ]; then
    echo "m-c7-allowlist-vacuous: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'if !checkAllowList\[id\] {' "${target}")" != "1" ]; then
    echo "m-c7-allowlist-vacuous: the allow-list check is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -c 'default:' "${target}")" != "1" ]; then
    echo "m-c7-allowlist-vacuous: wrapperFor's default case is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    src = f.read()

gate_anchor = '''	if !checkAllowList[id] {
		return sandbox.Result{}, fmt.Errorf("codeagent: check id %q is not on the v1 allow-list", id)
	}'''
gate_replacement = '''	if _, err := wrapperFor(id, ""); err != nil { // MUTANT m-c7-allowlist-vacuous: derived from the switch, not the map
		return sandbox.Result{}, fmt.Errorf("codeagent: check id %q is not on the v1 allow-list", id)
	}'''
if gate_anchor not in src:
    print("m-c7-allowlist-vacuous: gate anchor not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(gate_anchor, gate_replacement, 1)

switch_anchor = '''	default:
		return "", fmt.Errorf("codeagent: no wrapper for check id %q", id)'''
switch_replacement = '''	case CheckID("python.eval"): // MUTANT m-c7-allowlist-vacuous: recognized by the switch, never added to checkAllowList
		return fmt.Sprintf("exec(open(%s).read())\\n", quoted), nil
	default:
		return "", fmt.Errorf("codeagent: no wrapper for check id %q", id)'''
if switch_anchor not in src:
    print("m-c7-allowlist-vacuous: switch default anchor not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(switch_anchor, switch_replacement, 1)

with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c7-allowlist-vacuous' "${target}" || { echo "m-c7-allowlist-vacuous: marker absent — the mutation applied to nothing" >&2; exit 1; }
if ! grep -qF 'CheckID("python.eval")' "${target}"; then
    echo "m-c7-allowlist-vacuous: the switch case for python.eval did not land" >&2
    exit 1
fi
exit 0
