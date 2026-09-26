#!/usr/bin/env sh
# MUTANT for G-PEH-compare-b (24RETR-P21 Phase E harness, gates/phase-e-harness/CONTRACT.md §3).
#
# Deletes the cases_sha256 mismatch refusal in eval/phase2/compare/main.go. Without it, two grade runs
# against DIFFERENT cases.json content would be compared as if apples-to-apples — a real shippable defect:
# the whole point of pinning cases_sha256 in the JSON output is that a stale or hand-edited eval set on one
# side must not silently enter the go/no-go comparison.
set -eu

target=eval/phase2/compare/main.go
[ -f "${target}" ] || { echo "g-peh-compare-b: ${target} missing" >&2; exit 1; }

if [ "$(grep -cF 'if inc.CasesSHA256 != stu.CasesSHA256 {' "${target}")" != "1" ]; then
    echo "g-peh-compare-b: the cases_sha256 refusal is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

perl -0777 -pi -e 's/\tif inc\.CasesSHA256 != stu\.CasesSHA256 \{.*?\n\t\}\n(?=\tif inc\.Total)//s' "${target}"

if grep -qF 'if inc.CasesSHA256 != stu.CasesSHA256 {' "${target}"; then
    echo "g-peh-compare-b: the cases_sha256 refusal SURVIVES — mutation did not land" >&2
    exit 1
fi
# the other two refusals must survive untouched
if [ "$(grep -cF 'if inc.Total != stu.Total ||' "${target}")" != "1" ]; then
    echo "g-peh-compare-b: over-applied — the totals refusal was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'if inc.Threshold != stu.Threshold {' "${target}")" != "1" ]; then
    echo "g-peh-compare-b: over-applied — the threshold refusal was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build -o /dev/null ./eval/phase2/compare/ 2>&1); then
    echo "g-peh-compare-b: mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-peh-compare-b applied: cases_sha256 mismatch refusal removed — compare_grades now compares mismatched eval-set runs as if they were the same exam"
