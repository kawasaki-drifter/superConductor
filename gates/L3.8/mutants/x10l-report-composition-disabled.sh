#!/usr/bin/env sh
# MUTANT (X10l) — composition is wired into /v1/ask but forgotten on /v1/report: a realistic regression
# shape, not a hypothetical one (streamAnswer and streamReport each make their OWN
# agent.AssembleExplanation call, cmd/scd/verbs.go:986-987 and :1118-1119 — nothing forces the two call
# sites to stay in sync). This mutant passes `nil` as streamReport's ComposeFunc only; streamAnswer's call
# is untouched. services/agent/compose.go:30 — "nil ComposeFunc disables composition entirely (every
# measured candidate renders one span each)" — so /v1/report regresses to the pre-X10 one-span-per-claim
# form while /v1/ask keeps composing, which is exactly the "compose-step regression that hits /v1/report
# specifically (and not /v1/ask)" X10l's own CONTRACT.md §3 hole named as uncaught before this gate
# existed.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("cmd/scd/verbs.go")
src = p.read_text()

old = ('\texplanation := agent.AssembleExplanation(explainProposedTexts(proposed), rep.Lines, back,\n'
       '\t\trequest, e.composeFunc(ctx, model))\n')
new = ('\texplanation := agent.AssembleExplanation(explainProposedTexts(proposed), rep.Lines, back,\n'
       '\t\trequest, nil)\n')

if src.count(old) != 1:
    raise SystemExit(f"x10l-report-composition-disabled: expected exactly one occurrence of streamReport's AssembleExplanation call, found {src.count(old)}")
src = src.replace(old, new, 1)
p.write_text(src)

onDisk = p.read_text()
if "request, nil)" not in onDisk:
    raise SystemExit("x10l-report-composition-disabled: mutation did not persist to disk")
PY

if ! gofmt -e cmd/scd/verbs.go >/dev/null 2>&1; then
  echo "x10l-report-composition-disabled: cmd/scd/verbs.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
