#!/usr/bin/env sh
# MUTANT (G-CODEav, D-17/D-C9, 24CODE-P47) — removes `confine`'s empty/whitespace-ref guard entirely
# (`services/codeagent/codeagent.go`), restoring the pre-D-17 behavior where
# `filepath.Join(rootReal, "")` silently resolves to the workspace root itself. A real ship-able
# regression: an ambiguous `read` call with no path argument (H-code-m's own reproduced shape) again
# resolves to the mirror ROOT and fails downstream with a confusing directory-read error, instead of
# the explicit "path required" refusal naming the actual problem.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeav-restore-empty-to-root.sh
set -eu

target=services/codeagent/codeagent.go
if [ ! -f "${target}" ]; then
    echo "g-codeav-restore-empty-to-root: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = (
    '\tif strings.TrimSpace(ref) == "" {\n'
    '\t\t// An empty or whitespace-only ref is never "the root itself" — filepath.Join(rootReal, "") IS\n'
    '\t\t// rootReal, so without this guard a caller that forgot its argument silently gets handed the\n'
    '\t\t// whole workspace back (D-17, `D-C9`, `24CODE-P47`). Refuse outright, naming the actual problem,\n'
    '\t\t// rather than letting it fail downstream as a confusing directory-read or no-such-file error.\n'
    '\t\treturn "", fmt.Errorf("codeagent: path required")\n'
    '\t}\n'
)
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeav-restore-empty-to-root: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
replacement = '\t// MUTANT g-codeav-restore-empty-to-root: empty/whitespace-ref guard removed\n'
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeav-restore-empty-to-root' "${target}")" = "1" ] || { echo "g-codeav-restore-empty-to-root: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
