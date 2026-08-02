#!/usr/bin/env sh
# G-RH-j mutant (b) — THE CHEAPEST GREEN ON THE ROW, AND IT IS THE ONE THE GATE NAMES AS NOT GREEN.
#
# The launcher still asks `/api/tags` with its own `curl`, under the same destination discipline, and it
# still fails closed and loud. The one thing that changed is WHOSE endpoint it asks: `OLLAMA_HOST` — the
# vendored binary's own variable — now wins over the appliance's resolution when it is set.
#
# THIS IS A COMPLETELY PLAUSIBLE THING TO SHIP, and that is the point. It reads as *supporting Ollama's
# standard variable* — `cmd/scd/endpoint.go` adopts that variable by name, with an argument, so a builder
# copying that precedent one file over would write exactly this. What makes it wrong is the DIRECTION:
# `endpoint.go` reads `OLLAMA_HOST` as a last-resort INPUT to the one resolution, BELOW the appliance's own
# pin, and this reads it as an OVERRIDE above it. `G-RH-j`'s own failure text says it: *WHAT IS NOT GREEN
# is a second, independently-configured endpoint that happens to agree on an ordinary box.*
#
# On any ordinary box the two agree and nothing is visible. Off-loopback — the configuration
# `SC_OLLAMA_ENDPOINT` documents and `H-r54-4` measured — they are two machines, and the appliance decides
# whether its content-refusal layer's weights exist by asking the wrong one.
#
# Runs from the repo root (scripts/mutants.sh --apply cd's there). Explicit if/then. Verifies against CODE.
set -eu

f="scripts/run.sh"
target='"${ollama_root}/api/tags"'

if [ "$(grep -cF "$target" "$f")" -ne 1 ]; then
  echo "grh-j-b: the residency read does not name \${ollama_root}/api/tags exactly once — refusing to" >&2
  echo "  apply (it would mutate nothing and report success, docs/04 #3). RE-DERIVE this mutant against" >&2
  echo "  the property: the residency decision is answered by the host the APPLIANCE resolved." >&2
  exit 1
fi

# `\$` on the replacement side is a LITERAL dollar; the PATTERN spells no `$` at all, because perl
# INTERPOLATES before `\Q` quotes — a pattern written `\Q"${ollama_root}/api/tags"\E` reads the shell
# variable as a perl one, expands it to nothing, and the mutation silently does not apply. MEASURED here
# on the first draft of this file; the guard below is what caught it.
perl -i -pe 's{\{ollama_root\}/api/tags"}{{OLLAMA_HOST:-\${ollama_root}}/api/tags"}' "$f"

if ! grep -qF '"${OLLAMA_HOST:-${ollama_root}}/api/tags"' "$f"; then
  echo "grh-j-b: the second endpoint is not in the file — the mutation did not take." >&2
  exit 1
fi
if grep -qF "$target" "$f"; then
  echo "grh-j-b: the resolved-endpoint read survived, so the launcher is not asking a different host." >&2
  exit 1
fi
# AND THE CALL IS OTHERWISE UNTOUCHED. If `-q` or the fail-closed guard had gone with it, the RED would be
# 24SPILL-P16's or a fake control's, not this row's.
if ! grep -q 'curl -q -sf --noproxy' "$f"; then
  echo "grh-j-b: the invocation's own options changed. This mutant must move only the HOST." >&2
  exit 1
fi
if ! grep -qF 'Refusing to treat an unreadable answer' "$f"; then
  echo "grh-j-b: the fail-closed guard on the model list is gone. This mutant must move only the HOST." >&2
  exit 1
fi
