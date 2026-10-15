#!/usr/bin/env sh
# MUTANT (l37-blanket-widen-retrieval) — CONTRACT.md §5 item 8(b), "the one that matters" (`24THREAD-P2`):
# a "fix" that satisfies T10's THREADED arm by unconditionally widening the retrieval query — appending a
# fixed breadth term REGARDLESS of whether a thread exists or carried any text — rather than deriving the
# widening from the ACTUAL thread's own carried text. This is the shape of a fix that looks right against
# the threaded arm alone (it still contains the trigger term, same as genuine fusion) while being
# indistinguishable from "retrieval was simply made broader for everyone."
#
# PREDICTED EFFECT: T10's CONTROL goes RED — the identical solo follow-up (NO thread, zero prior turns)
# now ALSO carries the unconditional breadth term in its query, reaching the fixture's fuseSeededRetrieve
# branch and surfacing FUSESENT-4471 even though there is no thread to have fused it from. T10's own
# THREADED arm stays GREEN (it still carries the term, now by two routes instead of one). This is exactly
# the discrimination CONTRACT.md §1 T10 names the CONTROL arm to force.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "l37-blanket-widen-retrieval: ${f} missing" >&2; exit 1; }

python3 - "${f}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as fh:
    text = fh.read()

before = (
    '\tqs := priorQuestionsOldestFirst(turns)\n'
    '\tif len(qs) == 0 {\n'
    '\t\treturn question\n'
    '\t}\n'
    '\treturn question + " " + strings.Join(qs, " ")\n'
    '}\n'
)
after = (
    '\tqs := priorQuestionsOldestFirst(turns)\n'
    '\t// MUTANT l37-blanket-widen-retrieval: always widen, regardless of thread presence — not derived\n'
    '\t// from the actual thread\'s own carried text.\n'
    '\tqs = append(qs, "Harrow")\n'
    '\treturn question + " " + strings.Join(qs, " ")\n'
    '}\n'
)
n = text.count(before)
if n != 1:
    sys.stderr.write(
        "l37-blanket-widen-retrieval: expected anchor exactly once in " + path +
        "; found " + str(n) + " — ROTTED\n"
    )
    sys.exit(1)
text = text.replace(before, after, 1)
with open(path, "w") as fh:
    fh.write(text)
PYEOF

grep -qF 'MUTANT l37-blanket-widen-retrieval' "${f}" || { echo "l37-blanket-widen-retrieval: marker absent" >&2; exit 1; }
if ! buildout=$(CGO_ENABLED=1 go build ./cmd/scd/... 2>&1); then
    echo "l37-blanket-widen-retrieval: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "l37-blanket-widen-retrieval: applied and compiles"
