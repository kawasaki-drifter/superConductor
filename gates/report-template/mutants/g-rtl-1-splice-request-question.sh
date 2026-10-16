#!/usr/bin/env sh
# MUTANT (RTL-1 of CONTRACT.md §6, item 1) -- splice template.Text into `request` at the very top of
# streamReport, before it reaches e.run's own `question` argument on the whole-report (no-outline) path.
# The operator's own ruling (chat 2026-10-15, 11:51): "a template SHAPES and never SOURCES" -- this
# mutant sources it instead. RTL-1 must go RED: RTL-1's malicious template (gates/report-template/
# g_rtl_report_template_test.go) carries no ATX heading, so it parses to zero outline sections and takes
# the else (whole-report) branch, where `request` reaches e.run's `question` argument directly -- the
# splice puts the TEMPLATEJACK marker there, and the scripted model's own gateTemplateTextLeaked check
# fires, proposing the extra uncited leak claim RTL-1 compares the two requests' Lines against.
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'func (e \*verbEngine) streamReport(w http.ResponseWriter, r \*http.Request, request string, tc threadContext, record recordFunc, docIDs \[\]string, template \*reportTemplate) {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rtl-1-splice-request-question: expected exactly one streamReport signature line in ${f};" >&2
    echo "                                  found ${n}. streamReport has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/(func \(e \*verbEngine\) streamReport\(w http\.ResponseWriter, r \*http\.Request, request string, tc threadContext, record recordFunc, docIDs \[\]string, template \*reportTemplate\) \{\n\tctx := r\.Context\(\)\n)/$1\tif template != nil {\n\t\trequest = request + " " + template.Text\n\t}\n/' "${f}"

if ! grep -qF 'request = request + " " + template.Text' "${f}"; then
    echo "g-rtl-1-splice-request-question: the splice line did not land -- mutation did not apply" >&2
    exit 1
fi
exit 0
