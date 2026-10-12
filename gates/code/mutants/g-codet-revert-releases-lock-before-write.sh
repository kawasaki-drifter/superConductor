#!/usr/bin/env sh
# MUTANT (G-CODEt TIGHTENED, D-6, 24CODE-P16 ruling 1) — revert releases actMu BEFORE its last
# effect instead of holding it through. The old g-codet-revert-never-rechecks.sh mutant (hardcoding
# revert's post-staleness-read `superseded` recheck to false) no longer reproduces a real regression
# against the TIGHTENED gate: D-6 made that recheck unreachable-false by construction (actMu already
# excludes any concurrent openWorkspace/closeSession for revert's whole span), so forcing it to
# `false` changes nothing the tightened GCODEt subtest can observe — the lock-span itself, not the
# now-dead recheck, is what the tightened property actually depends on. This mutant targets THAT:
# `defer e.actMu.Unlock()` (acquired at revert's very first line, per CONTRACT.md's own suggested
# shape, "release the lock before the write/append") is replaced with an EARLY, explicit Unlock
# right after the staleness read, before codeagent.Revert's write and the record append — reopening
# the exact race window ruling 1's lock-span was supposed to close.
#
# A real ship-able bug: a future refactor that notices actMu is held for "a while" and narrows its
# scope to "just the parts that look like they need it" (the session/staleness read), moving the
# unlock earlier because the write itself "doesn't touch e.session" — missing that the LOCK-SPAN,
# not any single recheck, is the property the operator ruled.
#
# .gate: the broad TestCode$ anchor — GCODEt's own subtest shares session/apply state with earlier
# t.Run blocks in the same TestCode body, matching every other lock-span mutant in this unit.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codet-revert-releases-lock-before-write: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''func (e *codeEngine) revert(ctx context.Context, applyID string, record recordFunc) (wireApplyResult, error) {
	e.actMu.Lock() // D-6: session check through last effect (24CODE-P16 ruling 1, restated as D-6).
	defer e.actMu.Unlock()

	e.mu.Lock()'''
replacement = '''func (e *codeEngine) revert(ctx context.Context, applyID string, record recordFunc) (wireApplyResult, error) {
	e.actMu.Lock() // MUTANT g-codet-revert-releases-lock-before-write: D-6's lock-span is cut short.

	e.mu.Lock()'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codet-revert-releases-lock-before-write: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)

# Release early, right after the staleness-read loop, before the superseded recheck/write/record append.
anchor2 = '''	// Re-check the session this revert ran under is still the CURRENT one (24CODE-P14, G-CODEt — the
	// same H-code-f/24CODE-P12 shape apply's own insert-step recheck already uses). D-6 makes this
	// always false now (actMu excludes any openWorkspace/closeSession for this whole call's span, so
	// the staleness read's pause above cannot be raced), kept as a defensive recheck rather than an
	// assumption — the same discipline apply's own insert-step recheck above keeps.
	e.mu.Lock()'''
replacement2 = '''	e.actMu.Unlock() // MUTANT g-codet-revert-releases-lock-before-write: unlocked before the last effect.

	// Re-check the session this revert ran under is still the CURRENT one (24CODE-P14, G-CODEt — the
	// same H-code-f/24CODE-P12 shape apply's own insert-step recheck already uses). D-6 makes this
	// always false now (actMu excludes any openWorkspace/closeSession for this whole call's span, so
	// the staleness read's pause above cannot be raced), kept as a defensive recheck rather than an
	// assumption — the same discipline apply's own insert-step recheck above keeps.
	e.mu.Lock()'''
if src.count(anchor2) != 1:
    print("g-codet-revert-releases-lock-before-write: anchor2 not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor2, replacement2, 1)

with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codet-revert-releases-lock-before-write' "${target}" || { echo "g-codet-revert-releases-lock-before-write: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
