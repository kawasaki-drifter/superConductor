#!/usr/bin/env sh
# MUTANT (m-c13-unbounded-history) — AppendTurn must evict the OLDEST turn the instant len would
# exceed maxTurns — deterministic truncation, never an unbounded grower (CONTRACT.md §C13
# Forbidden: "an AppendTurn that grows past maxTurns under any call pattern").
#
# Delete the eviction in AppendTurn (services/codeagent/session.go) — turns accumulates forever.
# TestGL39C13c_TurnHistoryCappedKeepsMostRecent must go RED (Turns() has maxTurns+5 entries, not
# maxTurns).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c13-unbounded-history.sh   (gate, deterministic)
set -eu

target=services/codeagent/session.go
if [ ! -f "${target}" ]; then
    echo "m-c13-unbounded-history: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'if over := len(s.turns) - s.maxTurns; over > 0 {' "${target}")" != "1" ]; then
    echo "m-c13-unbounded-history: the eviction check is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if over := len(s.turns) - s.maxTurns; over > 0 {
		s.turns = s.turns[over:]
	}'''
replacement = '''	_ = s.maxTurns // MUTANT m-c13-unbounded-history: the eviction is deleted; turns grows forever'''
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c13-unbounded-history: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c13-unbounded-history' "${target}" || { echo "m-c13-unbounded-history: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0
