#!/usr/bin/env sh
# MUTANT (G-CODEbg, D-25, 24CODE-P58 item 3, D-C14) -- the python.unittest wrapper's failure print
# drops the run counts ("ran N, failures F, errors E") and reports only the first failing test's
# name and message. D-C14's ruling names the counts as their own required fact, distinct from the
# first-failure detail: a model cannot tell "1 of 12 tests broke" from "all 12 broke" without them,
# which changes whether the right next move is a small targeted fix or a full re-read. A real
# ship-able bug: a future edit that "streamlines" the print to just the actionable failure, dropping
# the summary line because it reads as redundant with the failure detail right next to it.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebg-unittest-drops-counts.sh
set -eu

target=services/codeagent/check.go
if [ ! -f "${target}" ]; then
    echo "g-codebg-unittest-drops-counts: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''    print("ran {}, failures {}, errors {}: {} {}".format(
        result.testsRun, len(result.failures), len(result.errors), test_case, _sc_cap(last)))
'''
replacement = '''    print("{} {}".format(test_case, _sc_cap(last)))  # MUTANT-g-codebg-unittest-drops-counts
'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebg-unittest-drops-counts: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT-g-codebg-unittest-drops-counts' "${target}")" = "1" ] || { echo "g-codebg-unittest-drops-counts: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
