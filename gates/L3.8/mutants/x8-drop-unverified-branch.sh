#!/usr/bin/env sh
# MUTANT (X8) — drop a refused-but-cited claim's citation instead of preserving it as `unverified`
# (today's actual pre-X8 behaviour — the regression this property exists to prevent re-introducing).
# CONTRACT.md §5's own named X8 mutant shape.
#
# Targets explain.go's AssembleExplanation per-claim switch: the `case len(unverified) > 0:` arm still
# fires (the condition is untouched, so `unverified` stays a real, referenced decision point — a mutant
# that deleted the arm outright would leave `unverified` unused and fail to COMPILE, which is a
# vacuous/unrealistic red, never a bug anyone could ship) but its BODY now does what `default` does:
# render the bare `unknown` gap and drop the attempted citation, instead of preserving it as
# `unverified`. This is a real, shippable regression — not a syntax break.
set -eu

python3 - <<'PY'
import pathlib
p = pathlib.Path("services/agent/explain.go")
src = p.read_text()

old = ('\t\tcase len(unverified) > 0:\n'
       '\t\t\t// X8: a candidate citation RESOLVED but the veto REFUSED it. Render the ATTEMPTED claim\'s\n'
       '\t\t\t// own drafted words (never AssembleReport\'s literal Unknown placeholder), carrying the\n'
       '\t\t\t// preserved citation — never measured, never dropped.\n'
       '\t\t\tcand.text = draftedText\n'
       '\t\t\tcand.state = SpanUnverified\n'
       '\t\t\tcand.citations = append([]string{}, unverified...)\n')
new = ('\t\tcase len(unverified) > 0:\n'
       '\t\t\tcand.text = draftedText\n'
       '\t\t\tcand.state = SpanUnknown\n')

if src.count(old) != 1:
    raise SystemExit(f"x8-drop-unverified-branch: expected exactly one occurrence of the unverified case arm, found {src.count(old)}")
src = src.replace(old, new, 1)
p.write_text(src)

onDisk = p.read_text()
if "cand.state = SpanUnverified" in onDisk:
    raise SystemExit("x8-drop-unverified-branch: mutation did not persist to disk")
PY

if ! gofmt -e services/agent/explain.go >/dev/null 2>&1; then
  echo "x8-drop-unverified-branch: services/agent/explain.go does not parse after the mutation." >&2
  exit 1
fi
exit 0
