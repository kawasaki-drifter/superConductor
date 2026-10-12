#!/usr/bin/env sh
# MUTANT (m-c5-no-spotlight) — workspace text reaching the model must be wrapped in
# guard.Spotlight, exactly like corpus text is (CONTRACT.md §C5: "one spotlight, two untrusted
# sources").
#
# Strip the guard.Spotlight(...) call from BOTH readHandler's result and searchHandler's
# per-match text (services/codeagent/tools.go), returning the raw mirror bytes unframed — the
# CONTRACT's own Forbidden clause verbatim: "any tool result that carries file-derived text NOT
# wrapped by guard.Spotlight."
# TestGL39C5a_ReadIsSpotlighted and TestGL39C5b_SearchMatchesAreSpotlighted must both go RED
# (guard.Unspotlight no longer finds a frame to parse).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c5-no-spotlight.sh   (gate, deterministic)
set -eu

target=services/codeagent/tools.go
if [ ! -f "${target}" ]; then
    echo "m-c5-no-spotlight: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'guard.Spotlight' "${target}")" != "3" ]; then
    echo "m-c5-no-spotlight: expected exactly three guard.Spotlight call sites (read, search, run_check)" >&2
    echo "  in ${target} — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as f:
    src = f.read()

anchor_read = 'out, err := json.Marshal(readResult{Text: guard.Spotlight(string(data))})'
repl_read = 'out, err := json.Marshal(readResult{Text: string(data)}) // MUTANT m-c5-no-spotlight: read unframed'
if anchor_read not in src:
    print("m-c5-no-spotlight: read anchor not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor_read, repl_read, 1)

anchor_search = 'matches = append(matches, searchMatch{Path: rel, Line: i + 1, Text: guard.Spotlight(line)})'
repl_search = 'matches = append(matches, searchMatch{Path: rel, Line: i + 1, Text: line}) // MUTANT m-c5-no-spotlight: search unframed'
if anchor_search not in src:
    print("m-c5-no-spotlight: search anchor not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor_search, repl_search, 1)

with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c5-no-spotlight' "${target}" || { echo "m-c5-no-spotlight: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
