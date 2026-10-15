#!/usr/bin/env sh
# MUTANT (G-CODEbg, D-25, 24CODE-P58 item 3, D-C14) -- _sc_diag's generic branch (every exception
# that is not a py_compile.PyCompileError or a SyntaxError -- i.e. the ValueError python.run's own
# G-CODEbg(a)/(c) subtests raise) drops the exception's TYPE NAME from the one-line diagnosis,
# reporting only str(exc)'s own message text. D-C14's ruling is explicit: "the exception TYPE and
# its top-level message" -- a model cannot distinguish a ValueError from a KeyError from the message
# text alone when the two share wording, so losing the type is the same class of regression as
# losing the message itself. A real ship-able bug: a future "simplify the diagnosis line" edit that
# keeps str(exc) and drops the type().__name__ prefix because it "looks redundant."
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebg-diag-drops-type.sh
set -eu

target=services/codeagent/check.go
if [ ! -f "${target}" ]; then
    echo "g-codebg-diag-drops-type: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '        line = "{}: {}".format(type(exc).__name__, exc)\n'
replacement = '        line = "{}".format(exc)  # MUTANT-g-codebg-diag-drops-type\n'
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebg-diag-drops-type: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT-g-codebg-diag-drops-type' "${target}")" = "1" ] || { echo "g-codebg-diag-drops-type: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
