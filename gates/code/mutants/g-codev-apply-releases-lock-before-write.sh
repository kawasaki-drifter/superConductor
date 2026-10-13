#!/usr/bin/env sh
# MUTANT (G-CODEv, D-6, 24CODE-P16 ruling 1) — apply releases actMu BEFORE its last effect (the
# capture-after-write read, the e.applies insert, the record append) instead of holding it through
# to the return. Same shape as g-codet-revert-releases-lock-before-write.sh, on apply's own call
# site (CONTRACT.md's own suggested mutant shape for G-CODEv: "same shape on apply's call site").
# D-6's lock-span is what is supposed to stop a concurrent POST /v1/code/workspace from completing
# while an apply is mid-flight; cutting the span short before the write reopens exactly that race.
#
# A real ship-able bug: a future refactor that, having seen the change-set-id check and the
# before-bytes capture happen quickly, moves the unlock earlier "since the slow part is the actual
# write" — not realising the write (codeagent.Apply, the capture-after-write read, the e.applies
# insert, the record append) is precisely the span the lock exists to protect.
#
# .gate: the broad TestCode$ anchor, matching every other lock-span mutant in this unit — GCODEv's
# subtest shares session/workspace state with earlier t.Run blocks in the same TestCode body.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
#
# RE-AUTHORED round r32 (24CODE-P17's D-9 record lever, built b30, dropped apply's `record recordFunc`
# parameter in favour of the `e.record` field — D-8, 24CODE-P22 ruling (iii), also inserted an
# `e.taskRunning` refusal between the lock acquire and the checkSession call). anchor1 matched the
# pre-D-8 four-line header exactly, so --verify-applies correctly ROTTED it ("anchor not found exactly
# once"). anchor2 (the codeagent.Apply call site itself) was untouched by either change and still
# matches as-is. Re-pointed anchor1 at the current three-line header, unique without the fourth line
# (the taskRunning block now sits between the header and checkSession, outside this anchor) — same
# single mutation: the defer removed, an explicit early unlock inserted right before codeagent.Apply's
# real write.
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codev-apply-releases-lock-before-write: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''func (e *codeEngine) apply(ctx context.Context, reqSession, changeSetID string, files []string) (wireApplyResult, error) {
	e.actMu.Lock() // D-6: session check through last effect (24CODE-P16 ruling 1, restated as D-6).
	defer e.actMu.Unlock()
'''
replacement = '''func (e *codeEngine) apply(ctx context.Context, reqSession, changeSetID string, files []string) (wireApplyResult, error) {
	e.actMu.Lock() // MUTANT g-codev-apply-releases-lock-before-write: D-6's lock-span is cut short.
'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codev-apply-releases-lock-before-write: anchor not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)

# Release early, right before codeagent.Apply's real write, the capture-after-write read, the
# e.applies insert and the record append.
anchor2 = '''	rec, err := codeagent.Apply(ws, changes, mirror, files)
	if err != nil {
		return wireApplyResult{}, fmt.Errorf("apply: %w", err)
	}'''
replacement2 = '''	e.actMu.Unlock() // MUTANT g-codev-apply-releases-lock-before-write: unlocked before the last effect.

	rec, err := codeagent.Apply(ws, changes, mirror, files)
	if err != nil {
		return wireApplyResult{}, fmt.Errorf("apply: %w", err)
	}'''
if src.count(anchor2) != 1:
    print("g-codev-apply-releases-lock-before-write: anchor2 not found exactly once — rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor2, replacement2, 1)

with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codev-apply-releases-lock-before-write' "${target}" || { echo "g-codev-apply-releases-lock-before-write: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
