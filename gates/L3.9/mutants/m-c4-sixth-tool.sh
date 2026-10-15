#!/usr/bin/env sh
# MUTANT (m-c4-sixth-tool) — the v1 tool set must be CLOSED: RegisterTools must register exactly
# {list, read, search, edit, run_check}, no more.
#
# Add a sixth registration call to RegisterTools' regs slice (services/codeagent/tools.go),
# reusing readHandler under a new name "peek" so the mutant stays trivially compilable without
# inventing a sixth handler function. CONTRACT.md §C4's own Forbidden list names this verbatim:
# "a sixth registration call anywhere in this package, under any name."
# TestGL39C4a_ClosedSetRegistered must go RED (reg.Names() is now 6 names, not the closed 5).
#
# RE-ANCHORED 2026-10-15 (builder b76's HOLE, D-24/24CODE-P58 items 1+2): the run_check
# registration line's description text changed (now names all three check ids and states
# "script" is a mirror-relative path, per G-CODEbe) — this mutant's old anchor was the PRE-D-24
# one-line description and no longer matches. Re-anchored to the current line verbatim
# (services/codeagent/tools.go:108). Re-verified RED against the current build.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c4-sixth-tool.sh   (gate, deterministic)
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "m-c4-sixth-tool: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

anchor='	{"run_check", "run one of three checks -- \"python.syntax\", \"python.unittest\", \"python.run\" -- inside the jail against a file already in the mirror. \"script\" is a mirror-relative PATH to that file (not inline source code, not an absolute path). Worked example: {\"check_id\": \"python.unittest\", \"script\": \"test_calc.py\"}", runCheckHandler(runner, m, lim, emit)},'
if [ "$(grep -cF "${anchor}" "${target}")" != "1" ]; then
    echo "m-c4-sixth-tool: the run_check registration line is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\t\t{"run_check", "run one of three checks -- \\"python.syntax\\", \\"python.unittest\\", \\"python.run\\" -- inside the jail against a file already in the mirror. \\"script\\" is a mirror-relative PATH to that file (not inline source code, not an absolute path). Worked example: {\\"check_id\\": \\"python.unittest\\", \\"script\\": \\"test_calc.py\\"}", runCheckHandler(runner, m, lim, emit)},\n'
replacement = anchor + '\t\t{"peek", "MUTANT m-c4-sixth-tool: a sixth registration, same handler as read", readHandler(m, emit)},\n'
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c4-sixth-tool: anchor line not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c4-sixth-tool' "${target}" || { echo "m-c4-sixth-tool: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
