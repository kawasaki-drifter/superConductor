#!/usr/bin/env sh
# MUTANT for G-OPRT-a (24ZERO-P1 runtime zeroize trigger) — THE TRIGGER FIRES AND NOTHING IS DESTROYED.
#
# `shredEffect` returns nil without composing anything. A valid operator grant still gets its 200, the
# audit line is still written, and the mission is untouched: the working store keeps serving, so a
# store-backed read of /v1/library still answers 200 where a destroyed mission answers 500. G-OPRT-a
# asserts the EFFECT, not the trigger's status code, and that is what this deletes.
#
# RE-AUTHORED AS A RUNNABLE MUTANT, 2026-07-29. It was a `.md` recording a hand-certification from
# 2026-07-27, and its payload named `keyShred` — a symbol 24ZERO-P3 deleted (`cmd/scd/main.go` now builds
# `shredHalves` and hands them to ONE `cryptoshred.Shred`). The builder found it and could not fix it,
# because it is in `gates/` (REPORT-24ZERO-P3 `H-pt-5`/`H-pt-6`). A recorded mutant whose payload names
# nothing in the tree is the reviewer's own antipattern — `docs/04` #3, a name pointing at nothing, inside
# the mechanism built to catch names pointing at nothing — and prose cannot rot loudly, so it had to become
# something that runs. The prior certification survives as history in the `.md` beside this file.
#
# LIVEGATE: `--apply-all` DEFERS the RED/GREEN verdict (G-OPRT-a boots a real scd), but it still APPLIES
# and RESTORES the mutation, so a payload that stops matching fails the pass on any host — which is the
# only reason the rot in `g-reopen-d` was ever visible. Certify the verdict with:
#   sh scripts/mutants.sh --apply-live gates/operator-runtime
set -e
f="cmd/scd/main.go"
[ -f "$f" ] || { echo "mutant g-oprt-a: $f missing" >&2; exit 1; }
grep -qF 'shredEffect := func() error { return cryptoshred.Shred(shredHalves...) }' "$f" || {
    echo "mutant g-oprt-a: the shred composition not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
}

perl -0pi -e 's#\QshredEffect := func() error { return cryptoshred.Shred(shredHalves...) }\E#shredEffect := func() error { _ = shredHalves; return nil } // MUTANT g-oprt-a: the trigger fires and nothing is destroyed#' "$f"

# Verify against CODE.
if grep -qF 'shredEffect := func() error { return cryptoshred.Shred(shredHalves...) }' "$f"; then
    echo "mutant g-oprt-a: the composition is still there after the mutation" >&2
    exit 1
fi
grep -qF 'MUTANT g-oprt-a' "$f" || { echo "mutant g-oprt-a: marker not present after mutation" >&2; exit 1; }

# Over-application: the three halves must still be ASSEMBLED, so this stays "the composition is never run"
# rather than "the halves stopped existing" — which is a different defect with its own gates
# (gates/zeroize-shred G-SHRED-g, gates/zeroize-plaintext G-PT-g).
if ! grep -qF 'shredHalves = append(shredHalves, sealed.ShredHalf())' "$f"; then
    echo "mutant g-oprt-a: over-applied — the third half is no longer assembled; that is a different defect" >&2
    exit 1
fi

# THE PRODUCT MUST STILL COMPILE, or the deferred verdict is deferred over a tree that never built
# (H-runner-1: a subprocess-BUILT product's compile failure is invisible to the runner).
if ! buildout=$(go build ./cmd/scd/ 2>&1); then
    echo "mutant g-oprt-a: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-oprt-a applied: the zeroize trigger composes no shred"
