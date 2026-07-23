#!/usr/bin/env sh
# MUTANT (G1.2h) — no raw traceback: a raise gets an honest notice, never the Python stack trace.
#
# Route the raw (swallowed) stderr into Result.Notice instead of the honest sentence. A raising probe
# then puts "Traceback (most recent call last)" into Notice and G1.2h goes red — a stack trace is a
# terminal leaking through "no terminal, ever" (docs/01 §8).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/L1.2  (livegate)
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g12h: ${target} missing — L1.2 unbuilt." >&2
    exit 1
fi

perl -i -pe 's!res\.Notice = "the generated code raised an error and produced no result"!res.Notice = stderr.String() // MUTANT-mh raw stderr surfaced!' "${target}"

# Verify against CODE (docs/04 #5).
if ! grep -q 'MUTANT-mh raw stderr surfaced' "${target}"; then
    echo "g12h: the leak-traceback mutation did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
