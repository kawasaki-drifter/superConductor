#!/usr/bin/env sh
# A04 mutant — reintroduce a FAKE CONTROL (`|| true`) on a load-bearing script line.
#
# This is the EXACT regression 24TRIP-P2 demonstrated: a `|| true` swallowed a failing
# check at scripts/run.sh:71 and SURVIVED 9 COMMITS behind the A03-red antipattern package
# (867a6ea..a324a30), because the package's whole-package verdict is permanently FAIL and no
# per-round observer looked at A04. The tripwire's antipattern observer must red on it.
#
# Runs from the repo root (scripts/mutants.sh --apply cd's there). Explicit if/then; no
# `grep && exit` ambiguity. Verifies against CODE, not comments.
set -eu

f="scripts/run.sh"
target='resident="$(ollama ls 2>/dev/null)"'

if ! grep -qF "$target" "$f"; then
  echo "a04 mutant: target line not present in $f — refusing to apply (would mutate nothing)" >&2
  exit 1
fi

# Append a fake control to the resident-model check: it now SILENTLY SUCCEEDS if ollama ls fails.
# Replacement is `$&` (the whole match) + ` || true` — NEVER re-type `$(...)` on the perl replacement
# side, where `$(` is perl's real-GID variable and would corrupt the line instead of appending.
perl -i -pe 's{\Qresident="$(ollama ls 2>/dev/null)"\E}{$& || true}' "$f"

# Verify the mutation actually took (A04 greps for the literal `|| true`).
if ! grep -qF '|| true' "$f"; then
  echo "a04 mutant: mutation did not take — bug in the mutant, not the code" >&2
  exit 1
fi
