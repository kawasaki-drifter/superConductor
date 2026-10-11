#!/usr/bin/env sh
# MUTANT (X6) — introduce nondeterminism in rendering. CONTRACT.md §5's own named X6 mutant shape:
# "introduce nondeterminism in rendering (e.g. span ORDER keyed on map iteration, or a timestamp/random
# id touching text) so two renders of the same envelope diverge byte-for-byte."
#
# This unit's own generic fixture question grounds exactly ONE citation (fixture-known-1), so the
# `groundedCitations` map synthesizeGlueCandidate sorts has only one element — removing the sort alone
# would not actually diverge between renders here (a one-element map iterates the same way every time).
# So this mutant takes CONTRACT.md's OTHER named shape instead: a per-call counter baked into the
# synthesized glue span's TEXT. The SAME question asked twice in the SAME booted session (X6's own
# premise) calls synthesizeGlueCandidate twice, and the counter differs between the two calls —
# divergent byte-for-byte renders, with no ingredient needed beyond calling the function twice.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/explain.go")
src = p.read_text()

old_import = "import (\n\t\"superconductor/api/envelope\"\n\t\"superconductor/api/grounding\"\n)\n"
new_import = "import (\n\t\"fmt\"\n\n\t\"superconductor/api/envelope\"\n\t\"superconductor/api/grounding\"\n)\n\nvar l38xMutantCallCount int\n"
if src.count(old_import) != 1:
    raise SystemExit(f"x6-nondeterministic-glue-counter: expected exactly one occurrence of the import block, found {src.count(old_import)}")
src = src.replace(old_import, new_import, 1)

old_text = '\treturn candidateSpan{\n\t\ttext:       "The measured facts above are drawn directly from the cited corpus material.",\n\t\tstate:      SpanMeasured,\n\t\tcitations:  ids,\n\t\tdraftedNew: false,\n\t}, true\n'
new_text = ('\tl38xMutantCallCount++\n'
            '\treturn candidateSpan{\n'
            '\t\ttext:       fmt.Sprintf("The measured facts above are drawn directly from the cited corpus material. (%d)", l38xMutantCallCount),\n'
            '\t\tstate:      SpanMeasured,\n'
            '\t\tcitations:  ids,\n'
            '\t\tdraftedNew: false,\n'
            '\t}, true\n')
if src.count(old_text) != 1:
    raise SystemExit(f"x6-nondeterministic-glue-counter: expected exactly one occurrence of the glue-candidate return, found {src.count(old_text)}")
src = src.replace(old_text, new_text, 1)

p.write_text(src)

onDisk = p.read_text()
if "l38xMutantCallCount" not in onDisk or '"fmt"' not in onDisk:
    raise SystemExit("x6-nondeterministic-glue-counter: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/explain.go >/dev/null 2>&1; then
  echo "x6-nondeterministic-glue-counter: services/agent/explain.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
