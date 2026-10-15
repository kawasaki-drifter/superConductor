#!/usr/bin/env sh
# MUTANT (G-CODEax, D-19, D-C10, 24CODE-P48) -- the `default` arm of the apply switch, which refuses
# any op value outside the closed {create,modify,delete} set, is emptied: an unknown op (e.g. a
# model-hallucinated "rename") now falls through with `effectErr` left at its declared nil, so the
# loop treats it as a no-op SUCCESS -- `cs.Note` records it, `applied` increments, and the call
# returns 200 with no refusal at all, instead of the tool error this property guards.
#
# A real ship-able bug: a refactor that adds a new op kind and, in doing so, turns the switch's
# default case into dead code it forgets to keep -- the same "the fallback arm quietly stops doing
# anything" shape as g-codez-flag-never-clears, here on the refusal path rather than a mutex flag.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeax-unknown-op-silently-applied.sh
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "g-codeax-unknown-op-silently-applied: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''			default:
				effectErr = fmt.Errorf("codeagent: edit: unknown op %q, valid ops are \\"create\\", \\"modify\\", \\"delete\\"", op.Op)
			}'''
replacement = '''			default:
				// MUTANT g-codeax-unknown-op-silently-applied: unknown op no longer refused.
			}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeax-unknown-op-silently-applied: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeax-unknown-op-silently-applied' "${target}")" = "1" ] || { echo "g-codeax-unknown-op-silently-applied: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
