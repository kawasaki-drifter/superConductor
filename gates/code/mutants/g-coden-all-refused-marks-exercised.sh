#!/usr/bin/env sh
# MUTANT (G-CODEn) — apply() marks the "apply" capability exercised on EVERY call that reaches the
# handler, regardless of whether anything was actually written (applyID stays "" on an all-refused
# call). Reproduces docs/04 #14 ("it executed" is not "it worked") one level down from where G-CODEf
# already draws it for `code` — the exact half CONTRACT.md's own row for G-CODEn names.
#
# A real ship-able bug: hoisting the Invoke call out of the `if len(rec.Applied) > 0` block because
# "the handler ran either way" — the same "helpful" shortcut G-CODEh's own mutant takes for session.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
#
# .gate is TestCode$, not the narrow subtest: this subtest reads status after GCODEk's all-refused
# apply call, which itself needs sessionID/changeSet.ID minted by earlier subtests (GCODEh/GCODEj) —
# a narrower -run pattern skips those and the precondition apply call never happens (g-codek's own
# mutant file already measured this for a sibling subtest).
#
# RE-AUTHORED round r27 (24CODE-P16's own b24 landed D-6/D-7 between the e.applies insert and this
# block: the insert's inline guard became a named `current` variable, reused again to gate a NEW
# record-append block this mutant's old anchor did not know existed, and `e.mu.Unlock()` moved to
# directly follow the insert rather than sitting at the end of the same `if` body). The anchor below
# used to match the insert-guard-through-Invoke span as one contiguous block; --verify-applies
# correctly ROTTED it ("anchor not found exactly once") once D-7's record-append block split that
# span in two. Re-targeted narrowly at the `if e.reg != nil { ... Invoke ... }` block alone, moved
# from INSIDE the `if len(rec.Applied) > 0 {` body to run unconditionally after it — the identical
# mutation (Invoke fires regardless of whether anything was actually applied), expressed against the
# current structure instead of restating D-6/D-7's own now-unrelated lines.
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-coden: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''		if e.reg != nil {
			// Marks the "apply" capability exercised — only a call that actually wrote at least one
			// file counts (docs/04 #14: "it executed" is not "it worked"); an all-refused call (zero
			// Applied, applyID stays "") must not flip it (C12, G-CODEn). This fires regardless of the
			// supersede check above: the write to disk happened for real, under the session that was
			// open at the time; whether the resulting apply_id is later revertable is independent of
			// whether the capability was exercised.
			_, _ = e.reg.Invoke(context.Background(), "apply", nil)
		}
	}

	return wireApplyResult{ApplyID: applyID, Applied: nonNilStrings(rec.Applied), Refused: toWireRefusals(rec.Refused)}, nil
}'''
replacement = '''	}

	if e.reg != nil {
		// MUTANT g-coden: invoked unconditionally -- an all-refused call (applyID == "") now marks
		// "apply" exercised too, the executed-is-not-worked breach G-CODEn exists to catch.
		_, _ = e.reg.Invoke(context.Background(), "apply", nil)
	}

	return wireApplyResult{ApplyID: applyID, Applied: nonNilStrings(rec.Applied), Refused: toWireRefusals(rec.Refused)}, nil
}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-coden: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-coden' "${target}" || { echo "g-coden: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
