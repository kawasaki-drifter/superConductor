#!/usr/bin/env sh
# MUTANT (G-DISP-e, "compute door touched") — CONTRACT.md §3: same shape as the report-door mutant, for
# /v1/compute's own direct handler (cmd/scd/compute.go's handleCompute) instead of the dispatched branch
# inside handleAsk (cmd/scd/verbs.go) — a different file, so this cannot collide with that one's anchor.
set -eu

f="cmd/scd/compute.go"
[ -f "${f}" ] || { echo "g-disp-e-compute-door-touched: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 's.compute.streamComputation(w, r, req.Question, s.recordEnvelope)' "${f}")" != "1" ]; then
    echo "g-disp-e-compute-door-touched: handleCompute's own call is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='s.compute.streamComputation(w, r, req.Question, s.recordEnvelope)' \
AFTER='s.verbs.streamAnswer(w, r, req.Question, s.recordEnvelope) // MUTANT g-disp-e-compute-door-touched: the direct /v1/compute door no longer reaches the sandboxed compute pipeline' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-disp-e-compute-door-touched' "${f}" || { echo "g-disp-e-compute-door-touched: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'MUTANT g-disp-e-compute-door-touched' "${f}")" != "1" ]; then
    echo "g-disp-e-compute-door-touched: the reroute was not written exactly once" >&2
    exit 1
fi
if grep -qF 's.compute.streamComputation(w, r, req.Question, s.recordEnvelope)' "${f}"; then
    echo "g-disp-e-compute-door-touched: handleCompute's original call still stands" >&2
    exit 1
fi
if ! buildout=$(go build ./cmd/scd/... 2>&1); then
    echo "g-disp-e-compute-door-touched: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-disp-e-compute-door-touched: applied and compiles"
