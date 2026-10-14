#!/usr/bin/env sh
# MUTANT (l37-fuse-reverted) — CONTRACT.md §5 item 8(a) (`24THREAD-P2`): a fix that builds the fused query
# but then reverts to the bare current-turn question only — threadFusedRetrievalQuery still computes `qs`
# (the thread's prior questions) but never folds them into the string actually handed to e.retrieve.
# PREDICTED EFFECT: T10's THREADED arm goes RED (turn 2's echo loses FUSESENT-4471 — the fused query never
# carries "harrow" again, so e.retrieve never reaches the fixture's fuseSeededRetrieve branch). T10's own
# CONTROL stays GREEN (it never depended on fusion in the first place — zero prior turns, zero qs, no
# change in observed behaviour). T1-T9 unaffected: none of their fixtures depend on this function returning
# anything other than the bare question for THEIR OWN queries (T9's own mechanism is threadChunks, a
# different function entirely).
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "l37-fuse-reverted: ${f} missing" >&2; exit 1; }

python3 - "${f}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as fh:
    text = fh.read()

before = '\treturn question + " " + strings.Join(qs, " ")\n}'
after = (
    '\treturn question // MUTANT l37-fuse-reverted: fusion computed then discarded, bare question only\n}'
)
n = text.count(before)
if n != 1:
    sys.stderr.write(
        "l37-fuse-reverted: expected anchor exactly once in " + path + "; found " + str(n) + " — ROTTED\n"
    )
    sys.exit(1)
text = text.replace(before, after, 1)
with open(path, "w") as fh:
    fh.write(text)
PYEOF

grep -qF 'MUTANT l37-fuse-reverted' "${f}" || { echo "l37-fuse-reverted: marker absent" >&2; exit 1; }
if ! buildout=$(CGO_ENABLED=1 go build ./cmd/scd/... 2>&1); then
    echo "l37-fuse-reverted: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "l37-fuse-reverted: applied and compiles"
