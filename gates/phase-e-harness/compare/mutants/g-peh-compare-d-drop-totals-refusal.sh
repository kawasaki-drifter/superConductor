#!/usr/bin/env sh
# MUTANT for G-PEH-compare-d (24RETR-P21 Phase E harness, gates/phase-e-harness/CONTRACT.md §3).
#
# Deletes the case-totals mismatch refusal — the one refusal that can trigger even when cases_sha256 and
# threshold both match (e.g. one run silently skipped cases, or read a truncated file that happened to hash
# the same on a partial read path). Without it, compare_grades would print a head-to-head over two runs that
# scored a different number of cases, an internally inconsistent comparison.
set -eu

target=eval/phase2/compare/main.go
[ -f "${target}" ] || { echo "g-peh-compare-d: ${target} missing" >&2; exit 1; }

if [ "$(grep -cF 'if inc.Total != stu.Total ||' "${target}")" != "1" ]; then
    echo "g-peh-compare-d: the totals refusal is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

perl -0777 -pi -e 's/\tif inc\.Total != stu\.Total \|\|.*?\n\t\}\n(?=\tif inc\.Threshold)//s' "${target}"

if grep -qF 'if inc.Total != stu.Total ||' "${target}"; then
    echo "g-peh-compare-d: the totals refusal SURVIVES — mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'if inc.CasesSHA256 != stu.CasesSHA256 {' "${target}")" != "1" ]; then
    echo "g-peh-compare-d: over-applied — the cases_sha256 refusal was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'if inc.Threshold != stu.Threshold {' "${target}")" != "1" ]; then
    echo "g-peh-compare-d: over-applied — the threshold refusal was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build -o /dev/null ./eval/phase2/compare/ 2>&1); then
    echo "g-peh-compare-d: mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-peh-compare-d applied: case-totals mismatch refusal removed — compare_grades now compares runs that scored a different number of cases"
