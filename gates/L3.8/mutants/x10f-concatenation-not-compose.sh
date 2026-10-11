#!/usr/bin/env sh
# MUTANT (X10f) — replace the generator-composer call with `918efef17`'s pairwise concatenation: glue
# constituent texts verbatim, two at a time, instead of drafting new wording via a real model call.
# CONTRACT.md §5's own named X10f mutant shape.
#
# Targets compose.go's composeBody: skips calling `compose`/`parseComposerReply` entirely and instead
# pairwise-concatenates the measured candidates' own drafted texts, by proposal order, exactly the
# pre-X10(f)-(j) mechanism X10f exists to forbid.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/compose.go")
src = p.read_text()

anchor = (
    "\tstatements, numberToIdx := buildComposeStatements(base, measuredIdx)\n"
    "\treply, err := compose(question, statements)\n"
    "\tif err != nil {\n"
    "\t\treturn base, nil // X10(i): a composer call failure is never an error — the span list, honestly\n"
    "\t}\n"
    "\tbodyLines, summaryLines, ok := parseComposerReply(reply)\n"
    "\tif !ok {\n"
    "\t\treturn base, nil // X10(i): an unparseable reply falls back the same way\n"
    "\t}\n"
    "\n"
    "\tabsorbed := make(map[int]bool, len(measuredIdx))\n"
    "\tvar composedBody []candidateSpan\n"
    "\tfor _, line := range bodyLines {\n"
    "\t\tidxs, cites, rok := resolveComposedLine(line, numberToIdx, base)\n"
    "\t\tif !rok {\n"
    "\t\t\tcontinue // X10(h): an unknown tag discards the whole line, never partially\n"
    "\t\t}\n"
    "\t\tif !composedSentenceVerified(cites, line.Text, bk) {\n"
    "\t\t\tcontinue // X10(b)/(g): the veto refused it — the claims it named fall back, unabsorbed\n"
    "\t\t}\n"
    "\t\tfor _, idx := range idxs {\n"
    "\t\t\tabsorbed[idx] = true\n"
    "\t\t}\n"
    "\t\tcomposedBody = append(composedBody, candidateSpan{\n"
    "\t\t\ttext: line.Text, state: SpanMeasured, citations: cites, draftedNew: true,\n"
    "\t\t})\n"
    "\t}\n"
)
if src.count(anchor) != 1:
    raise SystemExit(f"x10f-concatenation-not-compose: expected exactly one occurrence of the compose-call block, found {src.count(anchor)}")

replacement = (
    "\t_, _ = question, compose // MUTANT: the real composer call is never made\n"
    "\tvar summaryLines []composedLine // kept nil: this mutation drops the composed summary too\n"
    "\t_ = summaryLines\n"
    "\tabsorbed := make(map[int]bool, len(measuredIdx))\n"
    "\tvar composedBody []candidateSpan\n"
    "\tfor i := 0; i+1 < len(measuredIdx); i += 2 {\n"
    "\t\ta, b := measuredIdx[i], measuredIdx[i+1]\n"
    "\t\tcomposedBody = append(composedBody, candidateSpan{\n"
    "\t\t\ttext:       base[a].text + \" \" + base[b].text, // MUTANT: literal concatenation, no model call\n"
    "\t\t\tstate:      SpanMeasured,\n"
    "\t\t\tcitations:  append(append([]string{}, base[a].citations...), base[b].citations...),\n"
    "\t\t\tdraftedNew: true,\n"
    "\t\t})\n"
    "\t\tabsorbed[a] = true\n"
    "\t\tabsorbed[b] = true\n"
    "\t}\n"
)
src = src.replace(anchor, replacement, 1)
p.write_text(src)

onDisk = p.read_text()
if "the real composer call is never made" not in onDisk:
    raise SystemExit("x10f-concatenation-not-compose: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/compose.go >/dev/null 2>&1; then
  echo "x10f-concatenation-not-compose: services/agent/compose.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
