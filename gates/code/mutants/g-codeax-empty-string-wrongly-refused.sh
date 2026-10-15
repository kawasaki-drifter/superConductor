#!/usr/bin/env sh
# MUTANT (G-CODEax, D-19, D-C10, 24CODE-P48) -- the inverse regression on the property's OTHER edge:
# an explicitly present empty-string "data" (a deliberate truncation request, honoured today) starts
# getting conflated with absent/null and refused. A real ship-able bug: someone "simplifies" the type
# check into a single falsy test, the same shape that breaks "0", "false" and "" handling across
# countless APIs -- here it would silently make `edit` unable to truncate a file to zero bytes at
# all, a real capability loss, not merely a cosmetic error-message change.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeax-empty-string-wrongly-refused.sh
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "g-codeax-empty-string-wrongly-refused: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''			if _, isString := decoded.(string); !isString {
				return nil, fmt.Errorf("codeagent: edit(%q): op %q \\"data\\" must be a JSON string, not %s", op.Path, op.Op, string(rawData))
			}'''
replacement = '''			if s, isString := decoded.(string); !isString || s == "" { // MUTANT g-codeax-empty-string-wrongly-refused: an explicit "" is now wrongly refused too.
				return nil, fmt.Errorf("codeagent: edit(%q): op %q \\"data\\" must be a JSON string, not %s", op.Path, op.Op, string(rawData))
			}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeax-empty-string-wrongly-refused: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeax-empty-string-wrongly-refused' "${target}")" = "1" ] || { echo "g-codeax-empty-string-wrongly-refused: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
