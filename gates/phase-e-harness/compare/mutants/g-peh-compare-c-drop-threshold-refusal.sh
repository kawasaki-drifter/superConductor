#!/usr/bin/env sh
# MUTANT for G-PEH-compare-c (24RETR-P21 Phase E harness, gates/phase-e-harness/CONTRACT.md §3).
#
# Deletes the threshold mismatch refusal. Without it, a student graded at one threshold could be compared
# against an incumbent graded at a different one — not the same harness, and the comparison's whole premise
# ("same veto, same cases, only the ONNX artifact differs") would be silently false.
set -eu

target=eval/phase2/compare/main.go
[ -f "${target}" ] || { echo "g-peh-compare-c: ${target} missing" >&2; exit 1; }

if [ "$(grep -cF 'if inc.Threshold != stu.Threshold {' "${target}")" != "1" ]; then
    echo "g-peh-compare-c: the threshold refusal is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

perl -0777 -pi -e 's/\tif inc\.Threshold != stu\.Threshold \{\n.*?\n\t\}\n\n//s' "${target}"

if grep -qF 'if inc.Threshold != stu.Threshold {' "${target}"; then
    echo "g-peh-compare-c: the threshold refusal SURVIVES — mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'if inc.CasesSHA256 != stu.CasesSHA256 {' "${target}")" != "1" ]; then
    echo "g-peh-compare-c: over-applied — the cases_sha256 refusal was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'if inc.Total != stu.Total ||' "${target}")" != "1" ]; then
    echo "g-peh-compare-c: over-applied — the totals refusal was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build -o /dev/null ./eval/phase2/compare/ 2>&1); then
    echo "g-peh-compare-c: mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-peh-compare-c applied: threshold mismatch refusal removed — compare_grades now compares runs graded at different thresholds as if they were the same harness"
