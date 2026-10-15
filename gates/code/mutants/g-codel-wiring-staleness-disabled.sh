#!/usr/bin/env sh
# MUTANT (G-CODEl) — revert's own wiring-layer tamper-after-apply check (the thing that produces a
# graceful 200-with-refused response) is disabled, so a second concurrent edit made after apply is no
# longer caught at this layer.
#
# revert() correctly compares each applied path's current bytes against what apply() itself captured
# (`capp.after`) BEFORE calling codeagent.Revert, refusing the whole call (200 + a `refused` row) if
# any path was touched since apply. The sharpest observable form of the HOLE TODO-L3.9.md itself
# names ("now redundant with services/codeagent.Revert's own fix... whoever next touches
# cmd/scd/code.go can decide whether G-CODEl's refusal reason should keep coming from the wiring
# layer's own comparison") is exactly that: a developer, reading that HOLE, deletes the wiring-level
# comparison as "dead code" without re-deriving that removing it changes the WIRE CONTRACT this gate
# asserts — codeagent.Revert's own refusal (once reached) returns an error, which this handler turns
# into a 422, not the 200+refused shape G-CODEl requires. A real ship-able bug: "redundant" code that
# is actually carrying its own observable contract.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real jail + real binary)
#
# .gate pattern is the top-level `TestCode$`, not the narrower GCODEl subtest alone: this subtest's
# `applyID` comes from a closure variable assigned inside an EARLIER t.Run
# (GCODEk_apply_writes_exactly_the_diffed_bytes); `go test -run` skips non-matching subtests
# entirely, so a narrower pattern leaves applyID=="" and the subtest itself t.Skip()s on its own
# precondition check — measured: baseline reports PASS-with-skips, and the mutant then reads as
# VACUOUS for a reason that has nothing to do with the mutation. TestCode$ runs every t.Run in
# sequence, preserving applyID.
set -eu

target=cmd/scd/code.go
if [ ! -f "${target}" ]; then
    echo "g-codel: ${target} missing — CODE unbuilt." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''		if !bytes.Equal(cur, capp.after[path]) {
			refused = append(refused, wireApplyRefusal{Path: path, Reason: "stale"})
		}'''
replacement = '''		if false && !bytes.Equal(cur, capp.after[path]) { // MUTANT g-codel: wiring-level tamper-after-apply check disabled
			refused = append(refused, wireApplyRefusal{Path: path, Reason: "stale"})
		}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codel: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codel' "${target}" || { echo "g-codel: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
