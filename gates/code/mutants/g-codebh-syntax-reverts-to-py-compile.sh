#!/usr/bin/env sh
# MUTANT (G-CODEbh, 24CODE-P60) -- reverts python.syntax's in-memory compile() builtin back to
# py_compile.compile(path, doraise=True), the exact pre-fix defect this gate exists to close: a
# read-only "does this parse?" check attempts its own bytecode-cache write as a side effect again --
# either denied by the jail (PermissionError, outcome flips to "error" on syntactically valid
# source) or landing a __pycache__ directory inside the mirror, depending on the host's
# sys.pycache_prefix. A real ship-able regression: a future "simplify the syntax check" edit that
# reaches for the stdlib's own py_compile module instead of the builtin, not realizing it writes.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebh-syntax-reverts-to-py-compile.sh
set -eu

target=services/codeagent/check.go
if [ ! -f "${target}" ]; then
    echo "g-codebh-syntax-reverts-to-py-compile: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''try:
    with open(%s) as _sc_f:
        _sc_src = _sc_f.read()
    compile(_sc_src, %s, "exec")
    print("syntax OK: no errors")
except Exception as _sc_e:
    print(_sc_diag(_sc_e))
    sys.exit(1)
'''
replacement = '''try:
    import py_compile
    py_compile.compile(%s, doraise=True)  # MUTANT-g-codebh-syntax-reverts-to-py-compile
    _sc_unused = %s
    print("syntax OK: no errors")
except Exception as _sc_e:
    print(_sc_diag(_sc_e))
    sys.exit(1)
'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebh-syntax-reverts-to-py-compile: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT-g-codebh-syntax-reverts-to-py-compile' "${target}")" = "1" ] || { echo "g-codebh-syntax-reverts-to-py-compile: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
