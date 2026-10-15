#!/usr/bin/env sh
# MUTANT (G-CODEbc, D-23, D-C13, 24CODE-P57) -- reproduces the regression the whole windowing
# property exists to catch: a future "simplification" of Loop.Run drops the windowTranscript(...)
# call and sends the raw, ever-growing transcript straight to the model again -- exactly D-21's own
# unbounded-echo shape the prover's pass 21 measured (~23.6 KB/turn, linear, never amortizing).
# windowTranscript itself is left completely intact; only the one call site that wires it into the
# real production loop is reverted. A real ship-able bug: "transcript" read more naturally than
# "windowTranscript(transcript)" to a reviewer skimming a future diff, and the function would still
# compile, still be exported from nowhere, still pass go vet -- nothing but this property's own gate
# would ever notice.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/code/mutants/g-codebc-windowing-call-dropped.sh
set -eu

target=services/agent/loop.go
if [ ! -f "${target}" ]; then
    echo "g-codebc-windowing-call-dropped: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = "\t\ts, err := l.model.Turn(ctx, windowTranscript(transcript))\n"
replacement = "\t\ts, err := l.model.Turn(ctx, transcript) // MUTANT g-codebc-windowing-call-dropped\n"
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-codebc-windowing-call-dropped: anchor not found exactly once -- rotted", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

[ "$(grep -cF 'MUTANT g-codebc-windowing-call-dropped' "${target}")" = "1" ] || { echo "g-codebc-windowing-call-dropped: expected 1 marker -- mutation did not fully apply" >&2; exit 1; }
exit 0
