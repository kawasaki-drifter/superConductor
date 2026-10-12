#!/usr/bin/env sh
# MUTANT (G-CODEs, 24CODE-P3 item 3) — the zeroize composition's sixth half (the code-verb mirror root)
# is never appended to shredHalves, so a valid /v1/operator/zeroize grant answers 200 {"zeroized":true}
# while an open code session's model-generated edits remain fully readable on the same durable device
# the sealed store's own plaintext was just destroyed on — the exact pre-fix defect 24CODE-P3 item 3
# named, and the identical shape CENSUS-TRACKB-SEAL-S1 closed for computeRoot().
#
# A real ship-able bug: the fifth and sixth halves are two consecutive, near-identical `append` lines
# in the middle of a longer composition (StagingHalf, ComputeHalf, CodeMirrorHalf, sealed.ShredHalf,
# key halves). A future edit that reorders or drops one line while touching a neighbour — the ordinary
# shape of a merge or a "clean up this list" refactor — silently narrows what zeroize actually destroys,
# with the handler still returning 200 and no error anywhere to notice by.
#
# .gate is the standalone TestGCodes_ZeroizeDestroysAnOpenMirror — not a TestCode$ subtest, this gate
# boots its own sealed scd and needs no shared closure state from an earlier t.Run.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/code   (livegate: real sealed boot + RAM scratch)
set -eu

target=cmd/scd/main.go
if [ ! -f "${target}" ]; then
    echo "g-codes: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''			shredHalves = append(shredHalves, knowledge.CodeMirrorHalf(codeRoot(*runDir)))'''
replacement = '''			// MUTANT g-codes: the sixth half (code mirror root) is never appended to shredHalves'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codes: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-codes' "${target}" || { echo "g-codes: marker absent — mutation did not apply" >&2; exit 1; }
exit 0
