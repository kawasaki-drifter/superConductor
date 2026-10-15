#!/usr/bin/env sh
# MUTANT (X10i) — on composer failure (unparseable reply), drop the measured claims it was drafted from
# instead of rendering them verbatim. CONTRACT.md §5's own named X10i mutant shape — also the forcing
# lever X10d's own mutant needed (CONTRACT.md §5's X10d note); see REVIEW-r251 for why X10d itself still
# could not be given its own independent mutant even with this lever available (refused_claims is
# computed upstream of AssembleExplanation entirely, in cmd/scd/verbs.go, before compose.go ever runs).
#
# Targets compose.go's composeBody: on the `!ok` (unparseable reply) fallback — the branch
# l38ComposerFailQuestion's explicit trigger reaches — drops every measured candidate instead of
# returning `base` (the honest, unmerged span-list fallback) unchanged.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/compose.go")
src = p.read_text()

anchor = (
    "\tbodyLines, summaryLines, ok := parseComposerReply(reply)\n"
    "\tif !ok {\n"
    "\t\treturn base, nil // X10(i): an unparseable reply falls back the same way\n"
    "\t}\n"
)
if src.count(anchor) != 1:
    raise SystemExit(f"x10i-failure-drops-claims: expected exactly one occurrence of the parse-failure fallback, found {src.count(anchor)}")

replacement = (
    "\tbodyLines, summaryLines, ok := parseComposerReply(reply)\n"
    "\tif !ok {\n"
    "\t\t// MUTANT: drop the measured claims the failed compose call was drafted from, instead of\n"
    "\t\t// falling back to their verbatim span form.\n"
    "\t\tdropped := make(map[int]bool, len(measuredIdx))\n"
    "\t\tfor _, idx := range measuredIdx {\n"
    "\t\t\tdropped[idx] = true\n"
    "\t\t}\n"
    "\t\tvar kept []candidateSpan\n"
    "\t\tfor i, c := range base {\n"
    "\t\t\tif dropped[i] {\n"
    "\t\t\t\tcontinue\n"
    "\t\t\t}\n"
    "\t\t\tkept = append(kept, c)\n"
    "\t\t}\n"
    "\t\treturn kept, nil\n"
    "\t}\n"
)
src = src.replace(anchor, replacement, 1)
p.write_text(src)

onDisk = p.read_text()
if "drop the measured claims the failed compose call was drafted from" not in onDisk:
    raise SystemExit("x10i-failure-drops-claims: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/compose.go >/dev/null 2>&1; then
  echo "x10i-failure-drops-claims: services/agent/compose.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
