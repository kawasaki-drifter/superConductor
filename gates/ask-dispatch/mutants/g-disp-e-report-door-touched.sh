#!/usr/bin/env sh
# MUTANT (G-DISP-e, "report door touched") — CONTRACT.md §3: "the dispatcher changes /v1/report's own
# request/response shape ... -> G-DISP-e red." Reroutes handleReport's OWN call (the direct door, distinct
# from handleAsk's report branch which passes req.Question, not req.Request) through streamAnswer instead
# of streamReport — the shape of defect CONTRACT.md §0 names: this unit's addition bleeding into a door it
# is supposed to leave completely untouched.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "g-disp-e-report-door-touched: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 's.verbs.streamReport(w, r, req.Request, s.recordEnvelope)' "${f}")" != "1" ]; then
    echo "g-disp-e-report-door-touched: handleReport's own call is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='s.verbs.streamReport(w, r, req.Request, s.recordEnvelope)' \
AFTER='s.verbs.streamAnswer(w, r, req.Request, s.recordEnvelope) // MUTANT g-disp-e-report-door-touched: the direct /v1/report door no longer reaches AssembleReport' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-disp-e-report-door-touched' "${f}" || { echo "g-disp-e-report-door-touched: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'MUTANT g-disp-e-report-door-touched' "${f}")" != "1" ]; then
    echo "g-disp-e-report-door-touched: the reroute was not written exactly once" >&2
    exit 1
fi
if grep -qF 's.verbs.streamReport(w, r, req.Request, s.recordEnvelope)' "${f}"; then
    echo "g-disp-e-report-door-touched: handleReport's original call still stands" >&2
    exit 1
fi
if ! grep -qF 's.verbs.streamReport(w, r, req.Question, s.recordEnvelope)' "${f}"; then
    echo "g-disp-e-report-door-touched: over-applied — handleAsk's own report branch was disturbed" >&2
    exit 1
fi
if ! buildout=$(go build ./cmd/scd/... 2>&1); then
    echo "g-disp-e-report-door-touched: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-disp-e-report-door-touched: applied and compiles"
