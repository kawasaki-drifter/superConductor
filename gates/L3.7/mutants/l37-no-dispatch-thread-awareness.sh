#!/usr/bin/env sh
# MUTANT (l37-no-dispatch-thread-awareness) — CONTRACT.md §5 item 4: reverts classifyAskKind's own
# thread-awareness branch, so the dispatcher never consults priorKind and a report-continuing thread's
# refinement request falls back to the conservative Answer default.
# PREDICTED EFFECT: T8 goes RED (the threaded refinement comes back kind=="answer", not "report").
# T8's own CONTROL (no thread) and gates/ask-dispatch's G-DISP-a/b/c stay green: none of those depend
# on priorKind at all.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "l37-no-dispatch-thread-awareness: ${f} missing" >&2; exit 1; }

python3 - "${f}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as fh:
    text = fh.read()

before = (
    "\tif priorKind == envelope.Report {\n"
    "\t\treturn envelope.Report\n"
    "\t}\n"
)
after = (
    "\tif false && priorKind == envelope.Report { "
    "// MUTANT l37-no-dispatch-thread-awareness: a report-continuing thread never routes a refinement back to Report\n"
    "\t\treturn envelope.Report\n"
    "\t}\n"
)
n = text.count(before)
if n != 1:
    sys.stderr.write(
        "l37-no-dispatch-thread-awareness: expected anchor exactly once in " + path +
        "; found " + str(n) + ".\n"
    )
    sys.exit(1)
text = text.replace(before, after, 1)
with open(path, "w") as fh:
    fh.write(text)
PYEOF

grep -qF 'MUTANT l37-no-dispatch-thread-awareness' "${f}" || { echo "l37-no-dispatch-thread-awareness: marker absent" >&2; exit 1; }
if ! buildout=$(CGO_ENABLED=1 go build ./cmd/scd/... 2>&1); then
    echo "l37-no-dispatch-thread-awareness: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "l37-no-dispatch-thread-awareness: applied and compiles"
