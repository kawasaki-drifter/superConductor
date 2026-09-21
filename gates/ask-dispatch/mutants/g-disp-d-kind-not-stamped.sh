#!/usr/bin/env sh
# MUTANT (G-DISP-d, "kind not stamped") — CONTRACT.md §3: "the terminal result omits kind or leaves empty
# on any branch -> G-DISP-d red." G-DISP-d watches all three branches, including the pre-existing answer
# default this unit's own switch falls through to (CONTRACT.md §1: it is a floor/regression tripwire, not
# a new property) — so the only site whose deletion is a genuine defect this GATE (not gates/L1.3's own
# suite) certifies is the wire stamp on that default branch: streamAnswer's terminal `result` event.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "g-disp-d-kind-not-stamped: ${f} missing" >&2; exit 1; }

if [ "$(grep -cF 'Kind:          string(ans.Envelope.Kind),' "${f}")" != "1" ]; then
    echo "g-disp-d-kind-not-stamped: the answer-branch Kind stamp is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

BEFORE='Kind:          string(ans.Envelope.Kind),' \
AFTER='Kind:          "", // MUTANT g-disp-d-kind-not-stamped: the wire never learns which door it was served through' \
perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-disp-d-kind-not-stamped' "${f}" || { echo "g-disp-d-kind-not-stamped: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'MUTANT g-disp-d-kind-not-stamped' "${f}")" != "1" ]; then
    echo "g-disp-d-kind-not-stamped: the empty stamp was not written exactly once" >&2
    exit 1
fi
if grep -qF 'Kind:          string(ans.Envelope.Kind),' "${f}"; then
    echo "g-disp-d-kind-not-stamped: the original stamp still stands" >&2
    exit 1
fi
if ! buildout=$(go build ./cmd/scd/... 2>&1); then
    echo "g-disp-d-kind-not-stamped: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-disp-d-kind-not-stamped: applied and compiles"
