#!/usr/bin/env sh
# MUTANT (G-CODEax, D-19, D-C10, 24CODE-P51, prover pass 19) -- the type check that widened G-CODEax
# in round 73 is dropped: a create/modify op whose raw "data" key is PRESENT but carries the JSON
# literal null is no longer refused. `decoded` is computed (so the JSON-validity check above still
# runs) but never type-asserted, so `null` -- which decodes cleanly to a nil interface, no error --
# falls through to the apply loop. EditOp.Data stays at its zero value "" (encoding/json silently
# no-ops when unmarshaling a JSON null into a non-pointer string field), so the file is truncated
# with no error and no refusal -- exactly the hazard the prover's pass-19 probe measured.
#
# Deliberately independent of g-codeax-absent-data-key-silently-applied: that mutant guts the
# `!present` branch a few lines above and leaves this type check intact (so a null value, which IS
# present, would still be caught there); this one leaves `!present` intact and guts only the type
# assertion, so an absent key (caught earlier in the loop) is unaffected. The two mutants probe the
# two halves of 24CODE-P51's ruling ("a present null is not a present string") independently, as the
# ruling's own "treat null as present -> RED" wording asks for.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeax-null-data-silently-applied.sh
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "g-codeax-null-data-silently-applied: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''			if _, isString := decoded.(string); !isString {
				return nil, fmt.Errorf("codeagent: edit(%q): op %q \\"data\\" must be a JSON string, not %s", op.Path, op.Op, string(rawData))
			}'''
replacement = '''			_ = decoded // MUTANT g-codeax-null-data-silently-applied: the JSON-string type check never runs.'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeax-null-data-silently-applied: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeax-null-data-silently-applied' "${target}")" = "1" ] || { echo "g-codeax-null-data-silently-applied: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
