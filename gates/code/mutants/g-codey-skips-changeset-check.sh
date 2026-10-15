#!/usr/bin/env sh
# MUTANT (G-CODEy, C6, 24CODE-P3 item 2) — apply skips the change-set id comparison entirely: it
# applies whatever the mirror's CURRENT change-set contains regardless of the caller's named
# `change_set` id, reproducing the exact pre-fix defect ("codeEngine.apply applies whatever the
# mirror's current noted change-set contains regardless of what id the caller named").
#
# A real ship-able bug: a refactor that treats the change-set id as purely informational (e.g.
# "we'll just log it") rather than a precondition that must match before any bytes move — the same
# shape as accepting a stale ETag/If-Match header without checking it.
#
# .gate: the broad TestCode$ anchor — GCODEy's own subtest reads sessionID/changeSet.ID/
# workspaceRoot minted by earlier t.Run blocks in the same TestCode body (same reasoning
# g-codeo/g-codej/g-coden already use for session-closure-dependent subtests).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codey-skips-changeset-check: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	currentChangeSetID, err := changes.ID(mirror)
	if err != nil {
		return wireApplyResult{}, fmt.Errorf("apply: deriving the session's current change-set id: %w", err)
	}
	if changeSetID != currentChangeSetID {
		refused := make([]wireApplyRefusal, 0, len(files))
		for _, path := range files {
			refused = append(refused, wireApplyRefusal{Path: path, Reason: "stale"})
		}
		return wireApplyResult{ApplyID: "", Applied: []string{}, Refused: refused}, nil
	}'''
replacement = '''	currentChangeSetID, err := changes.ID(mirror)
	if err != nil {
		return wireApplyResult{}, fmt.Errorf("apply: deriving the session's current change-set id: %w", err)
	}
	_ = currentChangeSetID // MUTANT g-codey-skips-changeset-check: the mismatch comparison never runs.'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codey-skips-changeset-check: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codey-skips-changeset-check' "${target}" || { echo "g-codey-skips-changeset-check: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
