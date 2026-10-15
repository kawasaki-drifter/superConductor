#!/usr/bin/env sh
# MUTANT (m-c4-edit-vacuous) — `edit` must do REAL, honest work, not merely report success.
#
# docs/04's vacuous-success shape, reused: editHandler (services/codeagent/tools.go) stops calling
# m.WriteFile/m.Remove for each op but still calls cs.Note and still counts it as applied — a model
# told "edit succeeded" while the mirror never changed. CONTRACT.md §C4's Forbidden list: "an edit
# handler that... mutates the mirror WITHOUT a matching cs.Note call" names the INVERSE direction
# explicitly; this is the direction G-L39-C4d's own "both-halves discipline" comment calls out
# directly ("a registry that refused everything would pass a/b/c vacuously").
# TestGL39C4d_ToolsDoHonestWork must go RED (list() still shows doomed.py and omits new.py; read()
# never shows the modified content).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c4-edit-vacuous.sh   (gate, deterministic)
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "m-c4-edit-vacuous: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'effectErr = m.WriteFile(op.Path, \[\]byte(op.Data))' "${target}")" != "1" ]; then
    echo "m-c4-edit-vacuous: the edit handler's WriteFile call is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''			switch op.Op {
			case OpCreate, OpModify:
				effectErr = m.WriteFile(op.Path, []byte(op.Data))
			case OpDelete:
				effectErr = m.Remove(op.Path)
			default:
				effectErr = fmt.Errorf("codeagent: edit: unknown op %q", op.Op)
			}'''
replacement = '''			switch op.Op { // MUTANT m-c4-edit-vacuous: the mirror effect is skipped; only cs.Note still runs
			case OpCreate, OpModify, OpDelete:
				effectErr = nil
			default:
				effectErr = fmt.Errorf("codeagent: edit: unknown op %q", op.Op)
			}'''
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c4-edit-vacuous: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c4-edit-vacuous' "${target}" || { echo "m-c4-edit-vacuous: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
