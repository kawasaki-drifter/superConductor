#!/usr/bin/env sh
# MUTANT (G-CODEbg, D-25, 24CODE-P58 item 3, D-C14) -- _sc_cap still enforces the 512-byte cap (the
# message is genuinely cut, no silent pass-through of the whole line) but drops the " [truncated]"
# marker, so a cut message reads to the model as if it were the WHOLE message. D-C14's ruling names
# the marker as its own required fact, distinct from the cap itself: a model that trusts a truncated
# assertion message as complete may act on a wrong premise. A real ship-able bug: a future edit that
# changes the cap's own byte constant and, in passing, "cleans up" the marker string believing the
# slice alone is self-evident.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebg-cap-no-marker.sh
set -eu

target=services/codeagent/check.go
if [ ! -f "${target}" ]; then
    echo "g-codebg-cap-no-marker: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '        return b[:512].decode("utf-8", "ignore") + " [truncated]"\n'
replacement = '        return b[:512].decode("utf-8", "ignore")  # MUTANT-g-codebg-cap-no-marker\n'
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebg-cap-no-marker: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT-g-codebg-cap-no-marker' "${target}")" = "1" ] || { echo "g-codebg-cap-no-marker: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
