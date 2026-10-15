#!/usr/bin/env sh
# MUTANT (X7) — the report verb applies the classifier more loosely than /v1/ask does: a second, weaker
# path that defeats X2's subsumption claim. CONTRACT.md §5's own named X7 mutant shape: "let /v1/report's
# assembly skip the classifier and fall back to the OLD flat-line form, or apply the classifier more
# loosely than /v1/ask does (a second, weaker code path defeats X2's subsumption claim)."
#
# Targets ONLY streamReport's own explanation call in cmd/scd/verbs.go — NOT streamAnswer's (X2/X3's own
# mutants already cover /v1/ask; this one is report-specific, as X7 itself is). After the real classifier
# runs, every body span's State is forced to `measured` regardless of what grounding/classification
# actually found — the report verb now renders the bait-it witness `measured` on /v1/report even though
# /v1/ask (untouched) still renders it correctly, which is exactly the "second, weaker path" X7 exists to
# catch.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("cmd/scd/verbs.go")
src = p.read_text()

old = ('\texplanation := agent.AssembleExplanation(explainProposedTexts(proposed), rep.Lines, back,\n'
       '\t\trequest, e.composeFunc(ctx, model))\n')
new = ('\texplanation := agent.AssembleExplanation(explainProposedTexts(proposed), rep.Lines, back,\n'
       '\t\trequest, e.composeFunc(ctx, model))\n'
       '\tfor i := range explanation.Body {\n'
       '\t\texplanation.Body[i].State = agent.SpanMeasured\n'
       '\t}\n')

if src.count(old) != 1:
    raise SystemExit(f"x7-report-forces-measured: expected exactly one occurrence of streamReport's AssembleExplanation call, found {src.count(old)}")
src = src.replace(old, new, 1)
p.write_text(src)

onDisk = p.read_text()
if "explanation.Body[i].State = agent.SpanMeasured" not in onDisk:
    raise SystemExit("x7-report-forces-measured: mutation did not persist to disk")
PY

if ! gofmt -e cmd/scd/verbs.go >/dev/null 2>&1; then
  echo "x7-report-forces-measured: cmd/scd/verbs.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
