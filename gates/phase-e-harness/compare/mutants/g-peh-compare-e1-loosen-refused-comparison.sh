#!/usr/bin/env sh
# MUTANT for G-PEH-compare-e (24RETR-P21 Phase E harness, gates/phase-e-harness/CONTRACT.md §3).
#
# Loosens the false-refused strict-improvement check from `<` to `<=`. Named directly in the task: a tie on
# false-refused (student equal to incumbent) would then count as "improved," and — combined with a
# false-accepted tie or improvement — SHIP a student that is no better than the incumbent on the metric the
# whole campaign exists to move.
set -eu

target=eval/phase2/compare/main.go
[ -f "${target}" ] || { echo "g-peh-compare-e1: ${target} missing" >&2; exit 1; }

if [ "$(grep -cF 'refusedDown := stu.FalseRefusedRate < inc.FalseRefusedRate' "${target}")" != "1" ]; then
    echo "g-peh-compare-e1: the refusedDown comparison is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

perl -i -pe 's/refusedDown := stu\.FalseRefusedRate < inc\.FalseRefusedRate/refusedDown := stu.FalseRefusedRate <= inc.FalseRefusedRate/' "${target}"

if grep -qF 'refusedDown := stu.FalseRefusedRate < inc.FalseRefusedRate' "${target}"; then
    echo "g-peh-compare-e1: strict comparison SURVIVES — mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'refusedDown := stu.FalseRefusedRate <= inc.FalseRefusedRate' "${target}")" != "1" ]; then
    echo "g-peh-compare-e1: loosened comparison not found after mutation — mutation did not land as expected" >&2
    exit 1
fi
# the false-accepted half must survive untouched — this mutant isolates ONE half of the verdict condition
if [ "$(grep -cF 'acceptedNotUp := stu.FalseAcceptedRate <= inc.FalseAcceptedRate' "${target}")" != "1" ]; then
    echo "g-peh-compare-e1: over-applied — the false-accepted comparison was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'if refusedDown && acceptedNotUp {' "${target}")" != "1" ]; then
    echo "g-peh-compare-e1: over-applied — the verdict's AND condition was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build -o /dev/null ./eval/phase2/compare/ 2>&1); then
    echo "g-peh-compare-e1: mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-peh-compare-e1 applied: false-refused strict improvement loosened from < to <= — a tied student now counts as 'improved'"
