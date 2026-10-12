#!/usr/bin/env sh
# MUTANT (X9) — produce the summary from the model's draft directly, without checking each summary span
# against body's own measured spans. CONTRACT.md §5's own named X9 mutant shape, and
# docs/design/L3.8-explainer.md X9(b)'s own text, verbatim.
#
# Targets explain.go's assembleSummary: instead of filtering to body's OWN measured factual spans and
# restating each with its own citation set, the mutated function just copies `body` into `summary`
# wholesale — no Kind/State filter, no citation-membership check, and ignores composedSummary (the
# compose-stage input X10 added) entirely. The planted bait (an `unknown`-state factual span in body)
# now reaches `summary` verbatim, which is exactly the "second place for a fabricated fact to enter"
# X9 exists to forbid.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/explain.go")
src = p.read_text()

old_marker = "func assembleSummary(body []Span, composedSummary []Span) []Span {"
start = src.find(old_marker)
if start == -1:
    raise SystemExit("x9-summary-from-draft-directly: assembleSummary not found")
# The function ends at the first top-level closing brace on its own line after start.
end_marker = "\n}\n"
end = src.find(end_marker, start)
if end == -1:
    raise SystemExit("x9-summary-from-draft-directly: assembleSummary's closing brace not found")
end += len(end_marker)

old_fn = src[start:end]
if "bodyMeasuredCitations" in old_fn or "measured = append" in old_fn:
    pass  # sanity: this is assembleSummary's own body-filtering logic, not a neighbour function
new_fn = ("func assembleSummary(body []Span, composedSummary []Span) []Span {\n"
          "\tif len(body) == 0 {\n"
          "\t\treturn nil\n"
          "\t}\n"
          "\tsummary := make([]Span, len(body))\n"
          "\tcopy(summary, body)\n"
          "\treturn summary\n"
          "}\n")

src = src[:start] + new_fn + src[end:]
p.write_text(src)

onDisk = p.read_text()
if "copy(summary, body)" not in onDisk:
    raise SystemExit("x9-summary-from-draft-directly: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/explain.go >/dev/null 2>&1; then
  echo "x9-summary-from-draft-directly: services/agent/explain.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
