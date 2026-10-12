#!/usr/bin/env sh
# MUTANT (G-CODEm) — writeCodeWorkspaceRefusal's ErrAppliancePath case is dropped from the switch, so
# an appliance-path refusal (the model store root and the app root both resolve to this, once the
# forbidden set names them) reaches the wire with `refusal:""` instead of `refusal:"appliance-path"`.
# The 422 status is unaffected — this is the sharpest observable form of "the gate asserts the
# refusal's CODE, not a parsed error string" (CONTRACT.md's own words for G-CODEm/H-code-j): a case
# that silently falls out of the switch during a refactor still 422s, so a status-only check would
# stay green over it.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codem-refusal-code: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	refusal := ""
	switch {
	case errors.Is(err, codeagent.ErrAppliancePath):
		refusal = "appliance-path"
	case errors.Is(err, codeagent.ErrNotADirectory):
		refusal = "not-a-directory"
	case errors.Is(err, codeagent.ErrOverCap):
		refusal = "over-cap"
	}'''
replacement = '''	refusal := "" // MUTANT g-codem-refusal-code: ErrAppliancePath case dropped from the switch
	switch {
	case errors.Is(err, codeagent.ErrNotADirectory):
		refusal = "not-a-directory"
	case errors.Is(err, codeagent.ErrOverCap):
		refusal = "over-cap"
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codem-refusal-code: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codem-refusal-code' "${target}" || { echo "g-codem-refusal-code: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
