#!/usr/bin/env sh
# MUTANT (G-CODEbb, D-22, 24CODE-P56, second measurement) -- reproduces exactly the defect the round-
# r77 widening exists to catch: an op object sent under the wrong key (e.g. {"type": "modify", ...},
# no "op" key at all) no longer gets its own "the \"op\" key is missing" reply with a worked example.
# The raw-JSON presence check for "op" is dropped and the switch's default case falls straight back
# to b73's single generic message, which only re-lists the three valid op VALUES -- exactly what the
# hand's second measurement (05:50, same probe recipe) showed gpt-oss:20b receiving three times
# running (turns 6-8) without ever learning the KEY itself was wrong, because the message never says
# the word "op" is the expected key name, only that "modify"/"create"/"delete" are the expected
# values it already (wrongly) believes it supplied.
#
# A real ship-able bug: a refactor that "simplifies" the switch's default case back to one message,
# reasoning that an unknown op value and an absent op key are "the same kind of malformed call" --
# they look identical from inside editArgs (both decode to op.Op == "") and this is exactly that
# conflation, reverted.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebb-wrongkey-collapses-to-generic-error.sh
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "g-codebb-wrongkey-collapses-to-generic-error: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''		for i, op := range a.Ops {
			var effectErr error
			switch op.Op {
			case OpCreate, OpModify:
				effectErr = m.WriteFile(op.Path, []byte(op.Data))
			case OpDelete:
				effectErr = m.Remove(op.Path)
			default:
				// Distinguish "the \\"op\\" key was never present at all" (e.g. the model sent
				// {"type": "modify", ...}, no "op" key anywhere) from "the op key was present but held
				// an unrecognized value" (e.g. {"op": "replace", ...}) -- the same raw-JSON presence
				// technique D-19/D-C10/24CODE-P48 already uses for "data" above, applied to "op". The
				// former is a model that believes it IS sending a valid op, just under the wrong key: it
				// cannot recover from being told the three valid VALUES again, because it never named
				// the key wrong. It needs to be told the KEY ITSELF is missing, plus a worked example.
				opKeyPresent := false
				if i < len(raw.Ops) {
					_, opKeyPresent = raw.Ops[i]["op"]
				}
				if !opKeyPresent {
					effectErr = fmt.Errorf("codeagent: edit: op object has no \\"op\\" key at all -- "+
						"the key must be literally named \\"op\\" (not e.g. \\"type\\"), with a value of "+
						"\\"create\\", \\"modify\\", or \\"delete\\". Worked example: "+
						"{\\"op\\": \\"modify\\", \\"path\\": %q, \\"data\\": \\"<full new file text>\\"}", op.Path)
				} else {
					effectErr = fmt.Errorf("codeagent: edit: unknown op %q, valid ops are \\"create\\", \\"modify\\", \\"delete\\"", op.Op)
				}'''
replacement = '''		for _, op := range a.Ops {
			var effectErr error
			switch op.Op {
			case OpCreate, OpModify:
				effectErr = m.WriteFile(op.Path, []byte(op.Data))
			case OpDelete:
				effectErr = m.Remove(op.Path)
			default:
				// MUTANT g-codebb-wrongkey-collapses-to-generic-error: the op-key-presence
				// distinction is gone; absent and unrecognized both fall through to one message.
				effectErr = fmt.Errorf("codeagent: edit: unknown op %q, valid ops are \\"create\\", \\"modify\\", \\"delete\\"", op.Op)'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebb-wrongkey-collapses-to-generic-error: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codebb-wrongkey-collapses-to-generic-error' "${target}")" = "1" ] || { echo "g-codebb-wrongkey-collapses-to-generic-error: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
