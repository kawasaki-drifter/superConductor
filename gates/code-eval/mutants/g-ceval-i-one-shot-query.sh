#!/usr/bin/env sh
# MUTANT (G-CEVAL-i, 24CODE-P55) -- reverts wait_for_code_serving to the EXACT pre-fix shape run-3
# measured: one GET /v1/code query, no poll loop, returning immediately regardless of budget_s. This
# is the actual historical regression (run-3's gemma4:31b-it-qat entrant was written off as
# _boot_failure while the model was still loading) -- not a hypothetical, the shape this gate exists
# to keep from reappearing if some future edit "simplifies" the function back to a single call.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code-eval/mutants/g-ceval-i-one-shot-query.sh
set -eu

target=eval/code_bakeoff.py
if [ ! -f "${target}" ]; then
    echo "g-ceval-i-one-shot-query: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    src = f.read()

anchor = (
    "    start = time.time()\n"
    "    last_body = None\n"
    "    while True:\n"
    "        status, body = http_json(base, \"/v1/code\", token, method=\"GET\")\n"
    "        if status == 200:\n"
    "            last_body = body\n"
    "            if (body or {}).get(\"serving\") and (body or {}).get(\"model\") == tag:\n"
    "                return True, time.time() - start, last_body\n"
    "        elapsed = time.time() - start\n"
    "        if elapsed >= budget_s:\n"
    "            return False, elapsed, last_body\n"
    "        time.sleep(poll_interval_s)\n"
)
if src.count(anchor) != 1:
    print("g-ceval-i-one-shot-query: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)

replacement = (
    "    # MUTANT g-ceval-i-one-shot-query: ask once, return immediately -- the exact 24CODE-P55\n"
    "    # regression (run-3's gemma4:31b-it-qat measured as _boot_failure while still loading)\n"
    "    start = time.time()\n"
    "    status, body = http_json(base, \"/v1/code\", token, method=\"GET\")\n"
    "    if status == 200 and (body or {}).get(\"serving\") and (body or {}).get(\"model\") == tag:\n"
    "        return True, time.time() - start, body\n"
    "    return False, time.time() - start, body\n"
)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-ceval-i-one-shot-query' "${target}")" = "1" ] || { echo "g-ceval-i-one-shot-query: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
python3 -c "import ast; ast.parse(open('${target}').read())" || { echo "g-ceval-i-one-shot-query: mutated file is not valid Python" >&2; exit 1; }
exit 0
