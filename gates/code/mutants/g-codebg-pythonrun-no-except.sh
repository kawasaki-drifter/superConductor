#!/usr/bin/env sh
# MUTANT (G-CODEbg, D-25, 24CODE-P58 item 3, D-C14) -- reproduces the exact pre-fix defect D-25
# exists to close: the python.run wrapper's try/except is removed, so a raising script's own
# uncaught exception reaches the interpreter's own traceback path (stderr, never surfaced, per
# docs/01 §8) instead of being caught and diagnosed by _sc_diag on stdout. sandbox.go then collapses
# the outcome back to the single hardcoded generic sentence -- no exception type, no message, ever --
# the defect D-C14's ruling was written against. A real ship-able regression: a future refactor of
# wrapperFor that "simplifies" one case and drops its own try/except, trusting the preamble alone.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebg-pythonrun-no-except.sh
set -eu

target=services/codeagent/check.go
if [ ! -f "${target}" ]; then
    echo "g-codebg-pythonrun-no-except: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''try:
    with open(%s) as _sc_f:
        _sc_src = _sc_f.read()
    exec(compile(_sc_src, "<check>", "exec"))
    print("ran to completion, exit 0")
except Exception as _sc_e:
    print(_sc_diag(_sc_e))
    sys.exit(1)
'''
replacement = '''with open(%s) as _sc_f:
    _sc_src = _sc_f.read()
exec(compile(_sc_src, "<check>", "exec"))
print("ran to completion, exit 0")  # MUTANT-g-codebg-pythonrun-no-except
'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebg-pythonrun-no-except: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT-g-codebg-pythonrun-no-except' "${target}")" = "1" ] || { echo "g-codebg-pythonrun-no-except: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
