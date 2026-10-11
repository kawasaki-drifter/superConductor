#!/usr/bin/env sh
# MUTANT (X1) — stop downgrading an uncited factual span to `unknown`; let it render `measured` with
# `citations: []` instead. This is CONTRACT.md §5's own named X1 mutant shape: "let it render `measured`
# with `citations: []`. Must turn X1 red (a bare factual span escapes the dichotomy)."
#
# Targets explain.go's AssembleExplanation `default` branch of the per-claim switch — the ONE place a
# candidate with no surviving and no unverified citation is rendered `SpanUnknown`. Forcing it to
# `SpanMeasured` instead leaves `cand.citations` nil (untouched by this branch), so the rendered span is
# `kind=factual, state=measured, citations=[]` — exactly the bare span X1 forbids.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/explain.go")
src = p.read_text()

old = "\t\t\tcand.text = draftedText\n\t\t\tcand.state = SpanUnknown\n\t\t}\n"
new = "\t\t\tcand.text = draftedText\n\t\t\tcand.state = SpanMeasured\n\t\t}\n"

if src.count(old) != 1:
    raise SystemExit(f"x1-bare-measured-span: expected exactly one occurrence of the default-branch anchor, found {src.count(old)}")
src = src.replace(old, new, 1)
p.write_text(src)

onDisk = p.read_text()
if "cand.state = SpanMeasured" not in onDisk:
    raise SystemExit("x1-bare-measured-span: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/explain.go >/dev/null 2>&1; then
  echo "x1-bare-measured-span: services/agent/explain.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
