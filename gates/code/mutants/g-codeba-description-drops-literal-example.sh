#!/usr/bin/env sh
# MUTANT (G-CODEba, D-22, 24CODE-P56, second measurement) -- reproduces exactly the defect the
# round-r77 widening exists to catch: the wire-rendered "edit" tool description regresses to naming
# only the op VALUES and the data-content RULE in prose (b73's build, 717d0d22a) and drops the
# literal worked example object with the quoted keys "op", "path", "data" in order. b73's text still
# satisfies baNamesAllOps/baNamesDataContentRule -- a model can read "create/modify/delete" and
# "complete new content" -- but the hand's live second measurement (05:50, same probe recipe) showed
# gpt-oss:20b still emitting {"type":"modify",...} against exactly this text, because no rendered
# channel ever spells the key itself. Only baHasLiteralExampleObject must go RED.
#
# A real ship-able bug: a future edit to this description that "tidies" the wording and drops the
# worked example because the prose already "says what the keys are" -- this is precisely that
# regression, word for word b73's actual shipped text before the second measurement.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codeba-description-drops-literal-example.sh
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "g-codeba-description-drops-literal-example: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = r'''{"edit", "apply create/modify/delete operations to the mirror; each op is an object with the exact keys \"op\", \"path\", \"data\" -- op is one of \"create\", \"modify\", \"delete\"; each create/modify op's \"data\" key must carry the file's complete new content (not a diff/patch fragment). Worked example: {\"op\": \"modify\", \"path\": \"calc.py\", \"data\": \"<full new file text>\"}", editHandler(m, cs, emit)},'''
replacement = r'''{"edit", "apply create/modify/delete operations to the mirror; each create/modify op's \"data\" key must carry the file's complete new content (not a diff/patch fragment). MUTANT g-codeba-description-drops-literal-example: worked example removed.", editHandler(m, cs, emit)},'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codeba-description-drops-literal-example: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codeba-description-drops-literal-example' "${target}")" = "1" ] || { echo "g-codeba-description-drops-literal-example: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
