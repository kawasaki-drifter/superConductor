#!/usr/bin/env sh
# G-RH-j mutant (a) — REMOVE THE FIX. The residency decision goes back to the vendored binary.
#
# `24SPILL-P17` verbatim, restored. `run.sh` asks `${ollama_root}` — the endpoint the appliance RESOLVED —
# whether it is ALIVE, and then asks `ollama ls`, which reads `OLLAMA_HOST` (Ollama's own variable, which
# this launcher never sets for it), whether the CONTENT-GUARD model is resident. Two hosts, one decision,
# and the boot-time check on the appliance's refusal layer is answered by the one the appliance never
# named. This tree's own law: check-then-use must be the same OBJECT, not the same NAME — here it is not
# even the same name.
#
# THE MUTATION IS THE PRODUCT'S OWN PRIOR LINE, not an invention: `resident="$(ollama ls 2>/dev/null)"` is
# what `4538cc07` deleted, and everything downstream of it (`grep "^${model}\b"`, `grep "^${guard}\b"`)
# is left untouched — `ollama ls` prints a table whose first column is the tag, which is what those two
# lines have always read. So the launcher still WORKS on an ordinary box; it just decides somewhere else.
# That is what makes this a defect someone could ship rather than theatre.
#
# Runs from the repo root (scripts/mutants.sh --apply cd's there). Explicit if/then. Verifies against CODE.
set -eu

f="scripts/run.sh"

# The block, identified by its two ends. Both must be present and each exactly once, or the fix has moved
# and this mutant must be RE-DERIVED against the property (the residency decision is answered by the host
# the appliance resolved) rather than re-pointed.
n_tags="$(awk '/^[[:space:]]*#/ {next} /^tags="\$\(curl/ {n++} END {print n+0}' "$f")"
n_res="$(awk '/^[[:space:]]*#/ {next} /^resident="\$\(printf/ {n++} END {print n+0}' "$f")"
if [ "${n_tags}" -ne 1 ] || [ "${n_res}" -ne 1 ]; then
  echo "grh-j-a: the launcher's residency read is not the one-block shape this mutant was derived" >&2
  echo "  against (tags= x${n_tags}, resident= x${n_res}) — refusing to apply. It would mutate nothing" >&2
  echo "  and report success (docs/04 #3). RE-DERIVE, do not re-point." >&2
  exit 1
fi

# Replace the whole read-the-resolved-endpoint block with the vendored binary's own answer. `\$` on the
# replacement side is a LITERAL dollar: never re-type an unescaped `$(` there, where perl reads it as a
# variable.
perl -0777 -i -pe 's{^tags="\$\(curl.*?^resident="\$\(printf.*?\n}{resident="\$(ollama ls 2>/dev/null)"\n}ms' "$f"

if ! grep -qF 'resident="$(ollama ls 2>/dev/null)"' "$f"; then
  echo "grh-j-a: the vendored-binary read is not in the file — the mutation did not take." >&2
  exit 1
fi
if grep -q '^tags="\$(curl' "$f"; then
  echo "grh-j-a: the /api/tags read at the resolved endpoint survived — the mutation did not remove the" >&2
  echo "  thing under test, so a RED would not be attributable to this defect." >&2
  exit 1
fi
# AND THE DECISION IS STILL MADE. A launcher that stopped checking residency at all would red this gate's
# control cell instead of its property cells, which is a different finding wearing this one's name.
if [ "$(grep -c 'grep -q "\^\${guard}' "$f")" -ne 1 ]; then
  echo "grh-j-a: the guard-residency check is no longer present exactly once. This mutant must move WHERE" >&2
  echo "  the answer comes from, never whether the question is asked." >&2
  exit 1
fi
