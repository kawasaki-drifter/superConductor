#!/usr/bin/env sh
# G-RH-i mutant (a) — REMOVE THE FIX. Every `curl` the launcher runs consults its configuration file again.
#
# This is `24SPILL-P16` verbatim, restored: b57's shape, which refused ONE named destination mechanism
# (`--noproxy '*'`) and left `connect-to` — which curl reads from a configuration file whose LOCATION is an
# environment variable — free to move the socket. MEASURED by the prover at pass 88 over run.sh's lines
# executed verbatim: all three moved, the pinned daemon received nothing, and the peer received the
# appliance's `.run/token` BEARER and the operator's question body while `run.sh` read back the `200`s that
# are its green-banner condition.
#
# THE MUTATION IS A DELETION OF THE THING THE GATE GUARDS, not something adjacent: `--noproxy '*'` is left
# in place on every line, so what is removed is exactly and only *the invocation performs no configuration
# lookup*. A build that "fixed" P16 by adding one more refused knob would look like this.
#
# Runs from the repo root (scripts/mutants.sh --apply cd's there). Explicit if/then. Verifies against CODE.
set -eu

f="scripts/run.sh"

# Count the SITES, not a token: an anchor that can be satisfied by a comment is `H-r55-1`, and this file's
# header prose says `-q` a dozen times. `grep -c` over the executable form only.
before="$(grep -c 'curl -q ' "$f" || true)"
if [ "${before}" -lt 3 ]; then
  echo "grh-i-a: found ${before} \`curl -q \` invocation(s) in $f, expected the launcher's own (>=3) —" >&2
  echo "  refusing to apply. The fix this mutant removes is not where it was; RE-DERIVE this mutant" >&2
  echo "  against the property (every curl the shipped launcher runs performs no configuration lookup)," >&2
  echo "  never by re-pointing this grep." >&2
  exit 1
fi

perl -i -pe 's/\bcurl -q /curl /g' "$f"

after="$(grep -c 'curl -q ' "$f" || true)"
still="$(grep -c 'curl ' "$f" || true)"
if [ "${after}" -ne 0 ]; then
  echo "grh-i-a: ${after} \`curl -q \` invocation(s) survived the mutation — the mutant did not apply" >&2
  exit 1
fi
if [ "${still}" -lt "${before}" ]; then
  echo "grh-i-a: the mutation removed curl INVOCATIONS (${before} -> ${still}) rather than the -q on them." >&2
  echo "  That is not the defect under test; it is the launcher switched off." >&2
  exit 1
fi
if ! grep -q -- "--noproxy" "$f"; then
  echo "grh-i-a: --noproxy '*' is gone too. This mutant must remove ONE channel (the configuration-file" >&2
  echo "  lookup) and leave 24SPILL-P15's fix standing, or the gate reds for the wrong reason." >&2
  exit 1
fi
