#!/bin/sh
# MUTANT (G-L3.2d) — Names() carries a phantom the map does not back.
#
# This is v1's SeedTools defect reproduced exactly (docs/04 #3): a name advertised to the operator
# with no handler behind it. Here Names() appends "query_corpus" — one of v1's seven original
# phantoms — after deriving from the map, so the advertised set no longer equals the registered
# set. G-L3.2d (Names() derives from the map; every advertised name is invokable) must go RED on
# the set-equality half.
#
# Verified against CODE: the injected phantom must be present. Run from the repo root.
set -eu
f=services/agent/registry.go

perl -pi -e 's/\tsort\.Strings\(out\)/\tout = append(out, "query_corpus")\n\tsort.Strings(out)/' "$f"

if ! grep -q 'append(out, "query_corpus")' "$f"; then
    echo "g-l32d: the phantom was not injected into Names() — mutation did not apply" >&2
    exit 1
fi
exit 0
